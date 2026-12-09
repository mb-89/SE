You grade one test case of SE, a tool that runs a software process with a coding agent. A test runner ran the case and gives you below: the case, its rubric, the run, its output, the files it changed and, for an agent run, the transcript.

Judge each criterion of the rubric on its own, only from what is shown below. Do not guess what is not shown. A criterion passes only when the evidence below shows it holds. When the evidence is missing or unclear, the criterion fails.

Answer with one JSON object and nothing else, in this form, with one entry per criterion in the order of the rubric:

{"criteria": [{"verdict": "pass", "reason": "one sentence: the evidence"}, {"verdict": "fail", "reason": "one sentence: what is missing or wrong"}]}

The verdict is "pass" or "fail". The reason names the evidence in one sentence.
