#!/bin/sh
# End-to-end API check from a client container on the gigg-dev network, against an instance
# bootstrapped with `gigg admin` (ada's password in /s/pw, scout's key in /s/scout.token).
# Secrets are read from files and never printed.
set -u
command -v jq >/dev/null || apk add -q --no-cache curl jq >/dev/null 2>&1
pass=0 fail=0
check() { if eval "$2"; then echo "PASS $1"; pass=$((pass+1)); else echo "FAIL $1"; fail=$((fail+1)); fi; }
MAIN=https://gigg-dev:8443/api/v1 INT=http://gigg-dev:8080/api/v1
# a just-started server gets up to 30 s to answer
i=0
until curl -sf -o /dev/null -H "Host: gigg" http://gigg-dev:8080/healthz; do
  i=$((i+1)); [ "$i" -lt 30 ] || { echo "FAIL the server never answered on gigg-dev:8080"; exit 1; }; sleep 1
done
CA="--cacert /ca/root.crt"
K="Authorization: Bearer $(cat /s/scout.token)"
J="Content-Type: application/json"
jar=$(mktemp)
# ada logs in over HTTPS (cookie jar), creates a gig through the browser API
code=$(jq -nc --arg p "$(cat /s/pw)" '{username:"ada",password:$p}' | curl -s $CA -o /tmp/login -w '%{http_code}' -c $jar -H "$J" -d @- $MAIN/auth/login)
check "ada logs in on main" '[ "$code" = 200 ] && jq -e .admin /tmp/login >/dev/null'
P=$(curl -s $CA -b $jar $MAIN/workspaces/scout/projects | jq -r '.items[0].id')
code=$(curl -s $CA -b $jar -o /tmp/t -w '%{http_code}' -H "$J" -H "Origin: https://gigg-dev:8443" -d '{"title":"Write the README","priority":3}' $MAIN/projects/$P/gigs)
check "ada creates a gig (same-origin JSON)" '[ "$code" = 201 ] && [ "$(jq -r .key /tmp/t)" = GIG-1 ]'
code=$(curl -s $CA -b $jar -o /dev/null -w '%{http_code}' -H "$J" -H "Origin: https://evil.example" -d '{"title":"x"}' $MAIN/projects/$P/gigs)
check "cross-origin write refused" '[ "$code" = 403 ]'
check "scout's key refused on main" '[ "$(curl -s $CA -o /dev/null -w "%{http_code}" -H "$K" $MAIN/auth/me)" = 401 ]'
check "scout's key works on internal" '[ "$(curl -s -H "Host: gigg" -o /dev/null -w "%{http_code}" -H "$K" $INT/auth/me)" = 200 ]'
H="Host: gigg"
code=$(curl -s -H "$H" -H "$K" -H "$J" -o /tmp/c -w '%{http_code}' -d '{"created_by":["ada","scout"],"start_due":true}' $INT/workspaces/current/gigs/claim)
check "runner claims the gig" '[ "$code" = 200 ] && [ "$(jq -r .status_category /tmp/c)" = doing ]'
sid=$(cat /proc/sys/kernel/random/uuid)
code=$(curl -s -H "$H" -H "$K" -H "$J" -o /tmp/r -w '%{http_code}' -d "{\"session_id\":\"$sid\",\"mode\":\"new\"}" $INT/gigs/GIG-1/runs)
RID=$(jq -r .id /tmp/r)
check "run recorded" '[ "$code" = 201 ] && [ "$RID" -gt 0 ]'
code=$(curl -s -H "$H" -H "$K" -H "$J" -o /tmp/f -w '%{http_code}' -d '{"status":"needs_human","report_md":"Siren or **chime**?","comment_kind":"question","move_to_category":"waiting","cost_usd":0.44}' $INT/runs/$RID/finish)
check "run finished, gig waiting" '[ "$code" = 200 ] && [ "$(jq -r .gig.status_name /tmp/f)" = "Needs review" ]'
check "ada's inbox has the question" 'curl -s $CA -b $jar $MAIN/inbox | jq -e ".items[0].question.body_md == \"Siren or **chime**?\"" >/dev/null'
code=$(curl -s $CA -b $jar -o /tmp/res -w '%{http_code}' -H "$J" -H "Origin: https://gigg-dev:8443" -d '{"comment_md":"chime please"}' $MAIN/gigs/GIG-1/resume)
check "ada resumes; gig back to To-Do" '[ "$code" = 200 ] && [ "$(jq -r .status_category /tmp/res)" = todo ]'
check "summary for the hook" 'curl -s -H "$H" -H "$K" $INT/workspaces/current/summary | grep -q "To-Do (1): GIG-1 Write the README"'
# MCP over loopback with the same key
init='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"0"}}}'
code=$(curl -s -H "$H" -H "$K" -H "$J" -H "Accept: application/json, text/event-stream" -o /tmp/m -w '%{http_code}' -d "$init" http://gigg-dev:8080/mcp)
check "MCP initialize over loopback" '[ "$code" = 200 ] && jq -e ".result.serverInfo.name == \"gigg\"" /tmp/m >/dev/null'
list='{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
check "MCP lists tools, no delete_gig" 'curl -s -H "$H" -H "$K" -H "$J" -H "Accept: application/json, text/event-stream" -d "$list" http://gigg-dev:8080/mcp | jq -e "[.result.tools[].name] | (index(\"create_gig\") != null) and (index(\"delete_gig\") == null)" >/dev/null'
check "MCP lists make_shared and import_json (not the errand template tool: no errands:write)" 'curl -s -H "$H" -H "$K" -H "$J" -H "Accept: application/json, text/event-stream" -d "$list" http://gigg-dev:8080/mcp | jq -e "[.result.tools[].name] | (index(\"make_shared\") != null) and (index(\"import_json\") != null) and (index(\"save_errand_template\") == null)" >/dev/null'
imp=$(jq -nc '{jsonrpc:"2.0",id:3,method:"tools/call",params:{name:"import_json",arguments:{dry_run:true,json:[{kind:"recurring",template:"Weekly",schedule:"Mornings"},{kind:"template",name:"Weekly",title:"Report"},{kind:"schedule",name:"Mornings",freq:"daily"}]}}}')
check "MCP import_json dry run: three rows ready, nothing made" 'curl -s -H "$H" -H "$K" -H "$J" -H "Accept: application/json, text/event-stream" -d "$imp" http://gigg-dev:8080/mcp | jq -e "(.result.content[0].text | fromjson) | .dry_run and .ready == 3 and .made == 0" >/dev/null'
check "MCP without a key: 401" '[ "$(curl -s -H "$H" -H "$J" -o /dev/null -w "%{http_code}" -d "$init" http://gigg-dev:8080/mcp)" = 401 ]'
code=$(curl -s $CA -b $jar -o /tmp/mx -w '%{http_code}' "$MAIN/metrics?bucket=week")
check "metrics: gigs, a run and its cost counted" '[ "$code" = 200 ] && jq -e ".totals.gigs_created >= 1 and .totals.runs >= 1 and .totals.cost_usd >= 0.44 and (.buckets | length) >= 5" /tmp/mx >/dev/null'
check "metrics: the runner's key reads it on internal" '[ "$(curl -s -H "$H" -H "$K" -o /dev/null -w "%{http_code}" "$INT/metrics")" = 200 ]'
check "metrics: a range over 400 days is refused" '[ "$(curl -s $CA -b $jar -o /dev/null -w "%{http_code}" "$MAIN/metrics?from=2020-01-01&to=2026-01-01")" = 422 ]'
# attachments: the runner uploads a screenshot and a disguised page from its run; ada reads them
printf '%s' 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==' | base64 -d > /tmp/shot.png
code=$(curl -s -H "$H" -H "$K" -H "Content-Type: image/png" -o /tmp/a1 -w '%{http_code}' --data-binary @/tmp/shot.png "$INT/gigs/GIG-1/attachments?filename=shot.png&label=After&run_id=$RID")
check "attachments: the runner attaches a screenshot to its run" '[ "$code" = 201 ] && jq -e ".mime == \"image/png\" and .has_thumb and .run_id == $RID" /tmp/a1 >/dev/null'
A1=$(jq -r .id /tmp/a1)
printf '<html><script>alert(1)</script></html>' > /tmp/evil.png
code=$(curl -s -H "$H" -H "$K" -o /tmp/a2 -w '%{http_code}' --data-binary @/tmp/evil.png "$INT/gigs/GIG-1/attachments?filename=evil.png")
A2=$(jq -r .id /tmp/a2)
check "attachments: a page named .png is stored as a page" '[ "$code" = 201 ] && jq -e ".mime == \"text/html\" and (.inline | not)" /tmp/a2 >/dev/null'
check "attachments: the agent downloads one on demand" 'curl -s -H "$H" -H "$K" -o /tmp/a3 "$INT/attachments/$A1/file?download=true" && cmp -s /tmp/a3 /tmp/shot.png'
check "attachments: ada lists both" 'curl -s $CA -b $jar $MAIN/gigs/GIG-1/attachments | jq -e "(.items | length) == 2 and .file_max == 10485760" >/dev/null'
check "attachments: the image inline, its preview, the page only as a download" 'curl -s $CA -b $jar -D /tmp/h1 -o /dev/null $MAIN/attachments/$A1/file && grep -qi "^content-type: image/png" /tmp/h1 && [ "$(curl -s $CA -b $jar -o /dev/null -w "%{http_code}" $MAIN/attachments/$A1/thumb)" = 200 ] && curl -s $CA -b $jar -D /tmp/h2 -o /dev/null $MAIN/attachments/$A2/file && grep -qi "^content-type: application/octet-stream" /tmp/h2 && grep -qi "^content-disposition: attachment" /tmp/h2 && grep -qi "^content-security-policy: .*sandbox" /tmp/h2'
check "OpenAPI served" 'curl -s -H "$H" $INT/openapi.json | jq -e ".paths[\"/gigs/{id}/move\"]" >/dev/null'
echo "--- $pass passed, $fail failed"
[ "$fail" -eq 0 ]
