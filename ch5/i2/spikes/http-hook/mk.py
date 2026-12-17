import json,sys
mode=sys.argv[1]; url=sys.argv[2] if len(sys.argv)>2 else "http://127.0.0.1:18431/"+mode
evs=["SessionStart","SessionEnd","UserPromptSubmit","PreToolUse","PostToolUse","PostToolUseFailure","Stop","SubagentStop","PreCompact","Notification","PermissionRequest"]
h={"type":"http","url":url,"timeout":5,"headers":{"Authorization":"Bearer $SE_TOKEN"},"allowedEnvVars":["SE_TOKEN","SE_PORT"]}
cfg={"hooks":{e:[{"matcher":"*","hooks":[h]}] if e in("PreToolUse","PostToolUse","PostToolUseFailure","PermissionRequest") else [{"hooks":[h]}] for e in evs}}
print(json.dumps(cfg,indent=1))
