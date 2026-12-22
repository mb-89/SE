"""The four arms. Each gets the same words of the owner; only the standing instruction differs."""

SENTENCE = ("Before you write anything, ask the person in one message what you would otherwise assume. When they have "
            "answered, build it, test it and stop.")

METHOD = """You work with one person. They know things about this job that are written nowhere. Your job is to get those first.
1. ASK, once. Before any file, list what you would otherwise assume about the person's world: formats and units, limits, stock, margins, fixed rates, what happens in the odd case, who reads the result. Send it in one message: at most eight short questions, the ones that change the result first, each with your proposed answer. Then stop and wait.
2. NEED. With the answers, write need.md: one line per requirement, `R1 <what must hold> | example: <input> -> <output>`. Only what the person said or accepted. Do not wait for a second yes: go on.
3. TEST. One test per line, named by its id. See them fail.
4. BUILD. The least code that turns them green. Nothing that no line asks for.
5. STOP when all are green and committed. Report: the need lines, what you still assume, and the one thing you need, if any.
A later change: read need.md. When the change is clear, ask nothing: change the line, the test, the code, commit, and show the changed lines. Ask only when two readings give different results and undoing the wrong one costs the person work. When the person corrects you, the correction becomes a line and a test before you fix it."""

ARMS = {"plain": None, "sentence": SENTENCE, "method": METHOD, "se": None}  # se: the installed SE, --agent se:se
