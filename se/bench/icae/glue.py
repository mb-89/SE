# Glue to ICAE-Bench's own harness: the adapter calls it so that PRD, container and run records stay ICAE's.
# Run: <icae>/.venv/bin/python glue.py <icae dir> prepare|finish <json args>
# prepare follows harness/orchestrator.py process_repo steps 1 and 2; finish records step 3's outcome.
import json
import sys

root, cmd, a = sys.argv[1], sys.argv[2], json.loads(sys.argv[3])
sys.path.insert(0, root)
from harness import config as C, docker_env, prd as prd_mod, user_agent_client as ua  # noqa: E402
from harness.task_template import render_task_prompt  # noqa: E402

alias, append_id = a["alias"], a["append_id"]
if cmd == "prepare":
    ua.init_settings(append_id, a["config"])
    lang = C.prompt_language("base", alias)
    tar = C.resolve_docker_tar("base", alias)
    text = prd_mod.resolve_prd(alias, prd_type="fuzzy", append_id=append_id, user_host="127.0.0.1",
                               user_query_port=50002, user_model_name=a["config"]["user_model_name"],
                               query_count=a["config"]["query_count"], difficulty=a["config"]["difficulty"])
    code_path = C.code_path(append_id, alias)
    ct = docker_env.provision(alias, code_path, text, tar, clean_workdir=True, proxy=None,
                              no_proxy="localhost,127.0.0.1", hide_real_tag=False,
                              name_suffix=append_id[:8], scaffold_src=None)
    ua.update_repo_status(append_id, alias, {
        "code_path": str(code_path), "image": ct.image_tag, "real_key": C.key_for_alias(alias),
        "container_id": ct.container_id, "language": lang, "docker_tar": str(tar), "generation": "running"})
    print(json.dumps({"container_id": ct.container_id, "image": ct.image_tag, "code_path": str(code_path),
                      "language": lang, "prompt": render_task_prompt(alias, docker_id=ct.container_id, lang=lang)}))
elif cmd == "finish":
    ua.update_repo_status(append_id, alias, a["status"])
    print(json.dumps(ua.get_repo_status(append_id, alias)))
else:
    raise SystemExit("unknown command " + cmd)
