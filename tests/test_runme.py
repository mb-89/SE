"""RUNME.sh and RUNME.ps1, the generic pair every tool has (des-016), and the entries each project
declares in its se.toml, `[runme] lines`.

RUNME runs before anything else is on the machine, Python and uv among what it installs, and is the
same file in projects that hold no Python, so its logic stays shell and each file of the pair keeps
one entry-point test (the guidance note tests-spawn-no-processes), which runs every case of its
table in turn. The real RUNME.sh runs from a copy in a temporary folder, beside a se.toml of
the case's own, with fakes of `uname`, `id`, `sudo`, the package managers and the installers on a
PATH that holds nothing else, each recording its call: every route runs on every leg, the Windows
one in Git's bash. RUNME.ps1 runs only where PowerShell is (`-k powershell`, the Windows leg's own
step). The rest reads the files and starts nothing.
"""
from __future__ import annotations

import os
import re
import shutil
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import generated
import pytest
import se_modules
import se_runtimes
import se_workflows
from child_environment import environment
from shell_paths import BASH, WINDOWS, link_tools, sh, tool_path

ROOT = Path(__file__).resolve().parents[1]
PAIR = ("RUNME.sh", "RUNME.ps1")
# kern's application template, in the clone of kern se.toml pins (tests/conftest.py places it).
TEMPLATE = se_modules.kern_dir(ROOT) / "template"
CEILINGS = {"RUNME.sh": 70, "RUNME.ps1": 40}
# The tools RUNME.sh runs besides the fakes; nothing else is on the case's PATH.
TOOLS = ("sh", "awk", "sed", "dirname", "cat", "chmod", "mkdir", "touch", "tr", "printf")

# Records its call; `<name>-fails` in the home makes it fail; else, where it installs, it puts the
# command `<installs>` into the installed folder.
FAKE = """#!/bin/sh
echo "@NAME@ $*" >> "$HOME/calls"
echo "@NAME@ says hi"
[ -f "$HOME/@NAME@-fails" ] && exit 3
for pkg in "$@"; do
  case "$pkg" in -*|install|update|-q|-y|-n) continue ;; esac
  printf '#!/bin/sh\\necho "%s ran"\\n' "$pkg" > "$HOME/installed/$pkg"; chmod +x "$HOME/installed/$pkg"
done
exit 0
"""
FAKE_UNAME = '#!/bin/sh\necho "${FAKE_UNAME:-Linux}"\n'
FAKE_ID = '#!/bin/sh\necho "${FAKE_UID:-1000}"\n'
FAKE_SUDO = '#!/bin/sh\necho "sudo $*" >> "$HOME/calls"\n[ "$1" = -n ] && shift\nexec "$@"\n'
# The tool: its arguments one a line between brackets, its folder, and the exit code TOOL_EXIT names.
# On Windows its folder by drive (`pwd -W`): MSYS names the temporary folder /tmp or by its drive,
# as the mount table its running processes share has it.
TOOL = """#!/bin/sh
echo "pwd=$(pwd)"
for arg in "$@"; do echo "[$arg]"; done
exit "${TOOL_EXIT:-0}"
""".replace("$(pwd)", "$(pwd -W)" if WINDOWS else "$(pwd)")


def shown(path: Path) -> str:
    """`path` as the tool shows its folder."""
    return path.as_posix() if WINDOWS else str(path)


def script(path: Path, text: str) -> None:
    path.write_text(text, encoding="utf-8", newline="\n")
    path.chmod(0o755)


def make_box(folder: Path) -> tuple[Path, Path, Path]:
    """A project holding RUNME.sh and a tool, an empty home and a PATH of fakes, in `folder`."""
    project, home, fakes, installed = (folder / name for name in ("project", "home", "bin", "home/installed"))
    for place in (project, fakes, installed):
        place.mkdir(parents=True)
    shutil.copy2(ROOT / "RUNME.sh", project / "RUNME.sh")
    script(project / "tool", TOOL)
    link_tools(fakes, TOOLS)
    script(fakes / "uname", FAKE_UNAME)
    script(fakes / "id", FAKE_ID)
    script(fakes / "sudo", FAKE_SUDO)
    return project, home, fakes


def conf(project: Path, *lines: str) -> None:
    """The project's se.toml holding `lines` as RUNME's entries, as the runtime check writes them."""
    (project / "se.toml").write_text(se_runtimes.runme_settings(list(lines)), encoding="utf-8", newline="\n")


def fake(fakes: Path, *names: str) -> None:
    for name in names:
        script(fakes / name, FAKE.replace("@NAME@", name))


# The arguments cross into bash in variables, never on a Windows command line, which quotes them
# differently from the MSYS runtime (as RUNME.ps1 hands them over): this rebuilds them and runs RUNME.sh.
REBUILD = ('i=0; set --; while [ "$i" -lt "$ARGC" ]; do eval "set -- \\"\\$@\\" \\"\\${ARG_$i}\\""; '
           'i=$((i + 1)); done; exec "$RUNME" "$@"')


def runme(box, *args: str, cwd: Path | None = None, **variables: str) -> subprocess.CompletedProcess:
    project, home, fakes = box
    env = environment(HOME=sh(home), PATH=tool_path(fakes, home / "installed"), **variables,
                      RUNME=sh(project / "RUNME.sh"), REBUILD=REBUILD, ARGC=str(len(args)),
                      **{f"ARG_{i}": arg for i, arg in enumerate(args)})
    return subprocess.run([BASH, "-c", "eval $REBUILD"], env=env, capture_output=True, text=True,
                          timeout=60, cwd=cwd or project, stdin=subprocess.DEVNULL)


def calls(home: Path) -> list[str]:
    log = home / "calls"
    return log.read_text(encoding="utf-8").splitlines() if log.exists() else []


# RUNME.sh's cases: each takes a fresh box and the folder it lies in; its one entry-point test,
# below them, runs every case in turn.


def case_with_nothing_missing_runme_installs_nothing_prints_nothing_and_runs_the_tool(box, folder):
    project, home, fakes = box
    fake(fakes, "apt-get")
    conf(project, "need sh command sh", "get sh apt sh", 'run "$RUNME_ROOT/tool"')
    result = runme(box, "a")
    assert result.returncode == 0 and result.stderr == ""
    assert result.stdout == f"pwd={shown(project)}\n[a]\n"
    assert calls(home) == []


def case_a_missing_need_runs_its_first_fitting_way_on_stderr_then_the_tool(box, folder):
    project, home, fakes = box
    fake(fakes, "apt-get", "dnf")
    conf(project, "need hello command hello", "get hello brew hello", "get hello apt hello", "get hello dnf hello",
         'run "$RUNME_ROOT/tool"')
    result = runme(box, FAKE_UID="0")
    assert result.returncode == 0, result.stderr
    assert result.stdout == f"pwd={shown(project)}\n", "the installer's output goes to stderr"
    assert result.stderr.splitlines()[0] == ("RUNME: installing hello: apt-get update -q && "
                                             "apt-get install -y -q hello")
    assert "apt-get says hi" in result.stderr
    assert calls(home) == ["apt-get update -q", "apt-get install -y -q hello"], "as root, no sudo; dnf not tried"


ARGUMENTS = {"one": ("plain",), "spaces-quotes-empty": ("with space", 'a "quote"', "it's", ""),
             "help": ("--help",), "dashes-and-expansions": ("--", "-x", "$HOME", "*")}


def case_every_argument_reaches_the_tool_unchanged_in_the_callers_folder(box, folder):
    project, _, _ = box
    conf(project, 'run "$RUNME_ROOT/tool"')
    caller = folder / "elsewhere"
    caller.mkdir()
    for name, arguments in ARGUMENTS.items():
        result = runme(box, *arguments, cwd=caller)
        assert result.returncode == 0 and result.stderr == "", name
        assert result.stdout.splitlines() == [f"pwd={shown(caller)}", *(f"[{arg}]" for arg in arguments)], name


def case_the_tools_exit_code_is_runmes(box, folder):
    project, _, _ = box
    conf(project, 'run "$RUNME_ROOT/tool"')
    assert runme(box, TOOL_EXIT="7").returncode == 7


def case_apt_get_runs_with_sudo_n_without_a_terminal_and_a_failed_install_names_sudo(box, folder):
    project, home, fakes = box
    fake(fakes, "apt-get")
    (home / "apt-get-fails").touch()
    conf(project, "need hello command hello", "get hello apt hello", 'run "$RUNME_ROOT/tool"')
    result = runme(box)
    assert result.returncode == 1 and result.stdout == "", "the tool does not run"
    assert calls(home)[0] == "sudo -n apt-get update -q"
    assert result.stderr.splitlines()[-1] == ("RUNME: hello is missing; run: sudo apt-get update -q && "
                                              "sudo apt-get install -y -q hello")
    assert "sudo -n" not in result.stderr.splitlines()[-1]


def case_with_a_terminal_apt_get_runs_with_plain_sudo(box, folder):
    if WINDOWS or not hasattr(os, "openpty"):
        return  # a terminal for stdin: a pty
    project, home, fakes = box
    fake(fakes, "apt-get")
    conf(project, "need hello command hello", "get hello apt hello", 'run "$RUNME_ROOT/tool"')
    leader, follower = os.openpty()
    try:
        env = environment(HOME=sh(home), PATH=tool_path(fakes, home / "installed"))
        result = subprocess.run([BASH, sh(project / "RUNME.sh")], env=env, capture_output=True, text=True,
                                timeout=60, cwd=project, stdin=follower)
    finally:
        os.close(leader)
        os.close(follower)
    assert result.returncode == 0, result.stderr
    assert calls(home)[:2] == ["sudo apt-get update -q", "apt-get update -q"]


def case_dnf_where_apt_get_is_not(box, folder):
    project, home, fakes = box
    fake(fakes, "dnf")
    conf(project, "need hello command hello", "get hello apt hello", "get hello dnf hello", 'run "$RUNME_ROOT/tool"')
    result = runme(box, FAKE_UID="0")
    assert result.returncode == 0, result.stderr
    assert calls(home) == ["dnf install -y hello"]


def case_on_linux_without_apt_get_and_dnf_the_line_names_the_first_other_way_that_fits(box, folder):
    project, home, fakes = box
    conf(project, "need hello command hello", "get hello apt hello", "get hello unix false first",
         "get hello any false second", 'run "$RUNME_ROOT/tool"')
    result = runme(box)
    assert result.returncode == 1 and result.stdout == ""
    assert result.stderr.splitlines() == ["RUNME: installing hello: false first", "RUNME: installing hello: false second",
                                          "RUNME: hello is missing; run: false first"]


def case_a_need_no_way_fits_says_so_and_never_runs_the_tool(box, folder):
    project, _, _ = box
    conf(project, "need hello command hello", "get hello windows nothing-here", 'run "$RUNME_ROOT/tool"')
    result = runme(box)
    assert result.returncode == 1 and result.stdout == ""
    assert result.stderr == "RUNME: hello is missing; run: what installs it here (se.toml [runme] names no way)\n"


def case_a_command_way_runs_in_the_projects_folder(box, folder):
    project, _, _ = box
    conf(project, "need made file made", "get made unix touch made", 'run "$RUNME_ROOT/tool"')
    caller = folder / "caller"
    caller.mkdir()
    result = runme(box, cwd=caller)
    assert result.returncode == 0, result.stderr
    assert (project / "made").exists() and not (caller / "made").exists()


def case_a_file_need_counts_its_exe_twin(box, folder):
    project, home, _ = box
    (project / "tool.exe").touch()
    conf(project, "need built file tool2", "get built any false", 'run "$RUNME_ROOT/tool"')
    (project / "tool2.exe").touch()
    result = runme(box)
    assert result.returncode == 0 and result.stderr == "" and calls(home) == []


def case_path_lines_come_after_the_callers_path_and_a_tilde_is_the_home(box, folder):
    project, home, fakes = box
    (home / "tools").mkdir()
    script(home / "tools" / "hello", '#!/bin/sh\necho "home hello"\n')
    script(fakes / "hello", '#!/bin/sh\necho "caller hello"\n')
    conf(project, "path ~/tools", "path inside", "need hello command hello", """run sh -c 'hello; echo "$PATH"'""")
    result = runme(box)
    assert result.returncode == 0, result.stderr
    first, path = result.stdout.splitlines()
    assert first == "caller hello", "the caller's PATH comes first"
    assert path.endswith(f":{sh(home)}/tools:{sh(project)}/inside")


def case_without_a_se_toml_or_a_run_line_runme_says_so_and_exits_2(box, folder):
    project, _, _ = box
    result = runme(box)
    assert result.returncode == 2 and result.stderr == f"RUNME: no se.toml in {sh(project)}\n"
    (project / "se.toml").write_text('[project]\nversion = "1.0.0"\n', encoding="utf-8", newline="\n")
    result = runme(box)
    assert result.returncode == 2 and result.stderr == "RUNME: se.toml [runme] lines hold no run line\n"
    conf(project, "need sh command sh")
    result = runme(box)
    assert result.returncode == 2 and result.stderr == "RUNME: se.toml [runme] lines hold no run line\n"


# A se.toml as a person writes it: other tables, another `lines`, comments, CRLF line ends, a
# literal string holding `#`, a basic one holding both escapes RUNME reads.
SETTINGS = (
    '[project]\r\nlines = ["run false"]  # not RUNME\'s\r\n\r\n'
    "[runme]   # RUNME's own\r\n"
    "lines = [ 'path ~/x # not a comment', # a comment\r\n"
    '  # a comment line\r\n'
    '  "run \\"$RUNME_ROOT/tool\\" \'a \\\\ \\"b\\"\' \'#c\'"\r\n'
    ']\r\n[tests]\r\nlines = ["run false"]\r\n')


def case_runme_reads_its_entries_as_toml_reads_them(box, folder):
    project, home, _ = box
    (project / "se.toml").write_text(SETTINGS, encoding="utf-8", newline="")
    entries = se_runtimes.runme_lines(project)
    assert entries == ["path ~/x # not a comment", """run "$RUNME_ROOT/tool" 'a \\ "b"' '#c'"""]
    result = runme(box, "d")
    assert result.returncode == 0, result.stderr
    assert result.stdout.splitlines() == [f"pwd={shown(project)}", '[a \\ "b"]', "[#c]", "[d]"]


def case_an_entry_runme_cannot_read_refuses_naming_its_line(box, folder):
    project, _, _ = box
    for text, why in (('[runme]\nlines = [\n  "run \\t"\n]\n',
                       'line 3: RUNME reads no escape in a string but \\" and \\\\'),
                      ("[runme]\nlines = ['run true\n]\n", "line 2: a string does not end on its line")):
        (project / "se.toml").write_text(text, encoding="utf-8", newline="\n")
        result = runme(box)
        assert result.returncode == 2 and result.stdout == "", text
        assert result.stderr == f"RUNME: se.toml [runme] lines, {why}\n", text


def case_on_windows_winget_installs_and_path_is_read_again_from_the_registry(box, folder):
    project, home, fakes = box
    fake(fakes, "winget")
    # The registry's PATH, as PowerShell answers it, names the folder the installer filled.
    script(fakes / "powershell", '#!/bin/sh\necho "powershell" >> "$HOME/calls"\nprintf "C:\\\\later\\r\\n"\n')
    script(fakes / "cygpath", f'#!/bin/sh\necho "{sh(home)}/later"\n')
    (home / "later").mkdir()
    script(fakes / "winget", FAKE.replace("@NAME@", "winget").replace('"$HOME/installed/$pkg"', '"$HOME/later/$pkg"'))
    conf(project, "need Hello.Id command Hello.Id", "get Hello.Id apt hello", "get Hello.Id winget Hello.Id",
         'run "$RUNME_ROOT/tool"')
    result = runme(box, FAKE_UNAME="MINGW64_NT-10.0")
    assert result.returncode == 0, result.stderr
    assert result.stderr.splitlines()[0] == ("RUNME: installing Hello.Id: winget install --id Hello.Id -e --source winget "
                                             "--accept-package-agreements --accept-source-agreements")
    assert calls(home)[1] == "powershell", "PATH read again after the install"
    assert not any(line.startswith("sudo") for line in calls(home)), "no sudo on Windows"


def case_with_an_older_se_in_the_home_runme_places_the_pinned_one_once_then_runs_it(box, folder):
    """SE's own entries: its file need is placed once, by the bootstrap way."""
    project, home, fakes = box
    shutil.copy2(ROOT / "se.toml", project / "se.toml")
    for name in "git curl claude uv".split():
        script(fakes / name, "#!/bin/sh\n")
    script(fakes / "bash", f'#!/bin/sh\nexec "{sh(Path(BASH))}" "$@"\n')
    (home / ".se" / "bin").mkdir(parents=True)
    script(home / ".se" / "bin" / "se", '#!/bin/sh\necho "old se $*"\n')
    (project / "scripts").mkdir()
    script(project / "scripts" / "bootstrap.sh", """#!/bin/sh
echo "bootstrap $*" >> "$HOME/calls"
printf '#!/bin/sh\\necho "pinned se $*"\\n' > "$HOME/.se/bin/se"
mkdir -p .se/.runtime && echo 1.0.0 > .se/.runtime/runme-se
""")
    first = runme(box, "--help")
    assert first.returncode == 0, first.stderr
    assert first.stdout == "pinned se --help\n"
    assert first.stderr.splitlines()[0] == "RUNME: installing se: bash scripts/bootstrap.sh --binary"
    second = runme(box, "--help")
    assert second.stdout == "pinned se --help\n" and second.stderr == ""
    assert calls(home) == ["bootstrap --binary"], "placed once"


# The runtime check's machine door (scripts/se_runtimes.py `Machine.runme`) runs the real RUNME.sh
# beside the se.toml the check writes: tests/test_se_runtimes.py holds the door in this process
# with the shell door's fake, and these two cases hold it to the real RUNME.sh. Windows skips them:
# the sealed PATH holds shell shims and the runtime got is a shell script, neither of which Windows
# starts as a command.
RUNTIME_TOOLS = ("sh", "awk", "sed", "dirname", "cat", "chmod", "mkdir", "printf", "uname", "id")


def runtime_root(folder: Path, *entries: str) -> Path:
    """An application's root holding RUNME.sh beside a se.toml of `entries`, and a sealed PATH of
    RUNME's tools alone in `folder`/runtime-bin, so no runtime of the machine answers."""
    root = folder / "app"
    root.mkdir()
    link_tools(folder / "runtime-bin", RUNTIME_TOOLS)
    shutil.copy2(ROOT / "RUNME.sh", root / "RUNME.sh")
    conf(root, *entries)
    return root


def case_runme_gets_a_missing_runtime_from_the_entries_the_runtime_check_writes(box, folder):
    if WINDOWS:
        return
    root = runtime_root(folder, "path runtimes",
                        "get node unix mkdir -p runtimes && printf '#!/bin/sh\\necho v20.11.1\\n' > runtimes/node"
                        " && chmod +x runtimes/node",
                        "run true")
    needs = [se_runtimes.Need("node", "^20", ("app", "lib"))]
    with pytest.MonkeyPatch.context() as patch:
        patch.setenv("PATH", str(folder / "runtime-bin"))
        said = se_runtimes.check(root, needs, se_runtimes.machine({}, root))
    assert said == ["runtime node 20.11.1: got through RUNME (for app -> lib)"]
    assert (root / "runtimes" / "node").is_file(), "the get line ran in the root, as RUNME runs it there"


def case_runmes_own_remedy_names_a_runtime_the_runtime_check_could_not_get(box, folder):
    if WINDOWS:
        return
    root = runtime_root(folder, "get node unix exit 3", "run true")
    with pytest.MonkeyPatch.context() as patch, pytest.raises(se_runtimes.ModuleError) as refused:
        patch.setenv("PATH", str(folder / "runtime-bin"))
        se_runtimes.check(root, [se_runtimes.Need("node", "^20", ("app",))], se_runtimes.machine({}, root))
    assert str(refused.value).splitlines()[1] == "  node ^20 (for app): missing; RUNME could not get it: node is " \
                                                 f"missing; run: cd {root.as_posix()} && exit 3"


CASES = [value for name, value in list(globals().items()) if name.startswith("case_")]
# The cases that set this process's own PATH, which every other case reads: they run alone, after
# the rest ran side by side.
ALONE = (case_runme_gets_a_missing_runtime_from_the_entries_the_runtime_check_writes,
         case_runmes_own_remedy_names_a_runtime_the_runtime_check_could_not_get)


def run_case(case, tmp_path: Path) -> None:
    folder = tmp_path / case.__name__.removeprefix("case_")[:40]
    try:
        case(make_box(folder), folder)
    except AssertionError as failed:
        raise AssertionError(f"{case.__name__}: {failed}") from failed


@pytest.mark.skipif(BASH is None, reason="RUNME.sh runs in sh")
@pytest.mark.spawns("entry: RUNME.sh")
def test_runme_sh_installs_what_its_se_toml_declares_and_runs_the_tool(tmp_path):
    """RUNME.sh's one entry-point test: every case above, each in a folder of its own, against the
    real RUNME.sh in sh. The cases run side by side: each starts sh a few times, and on Windows an
    MSYS sh takes seconds to start, so in turn they took 78 s."""
    assert CASES
    with ThreadPoolExecutor(max_workers=8) as pool:
        for running in [pool.submit(run_case, case, tmp_path) for case in CASES if case not in ALONE]:
            running.result()
    for case in ALONE:
        run_case(case, tmp_path)


# SE's own declaration.
def needs(entries: list[str]) -> list[str]:
    seen: list[str] = []
    for line in entries:
        parts = line.split()
        if parts[:1] == ["need"] and parts[1] not in seen:
            seen.append(parts[1])
    return seen


def test_ses_entries_declare_what_se_needs_in_order_and_run_se():
    entries = se_runtimes.runme_lines(ROOT)
    assert needs(entries) == "git curl bash claude uv se".split()
    assert [line for line in entries if line.startswith("run ")] == ["run se"]
    assert "need se file .se/.runtime/runme-se" in entries
    assert "get se any bash scripts/bootstrap.sh --binary" in entries


def test_se_holds_no_runme_conf():
    """RUNME reads se.toml alone: no RUNME.conf anywhere in SE's checkout (the walk skips dot folders)."""
    for folder, dirs, files in os.walk(ROOT):
        dirs[:] = [d for d in dirs if not d.startswith(".") and d not in ("node_modules", "__pycache__")]
        assert "RUNME.conf" not in files, Path(folder) / "RUNME.conf"


# The pair itself, the same in every project. kern's template carries a copy with its own entries;
# while the template at SE's kern pin still holds the RUNME.conf the former pair read, its copy is
# that former pair, and the ticket to kern in the field report of the change that moved RUNME's
# entries into se.toml moves it (docs/components.md "The application contract").
KERN_FOLLOWS = not (TEMPLATE / "RUNME.conf").exists()


def declarations() -> dict[Path, list[str]]:
    """RUNME's entries by the file that holds them: SE's se.toml, and kern's template's se.toml or,
    while it holds one, its RUNME.conf."""
    template = (TEMPLATE / "se.toml", se_runtimes.runme_lines(TEMPLATE)) if KERN_FOLLOWS else (
        TEMPLATE / "RUNME.conf", [line for line in (TEMPLATE / "RUNME.conf").read_text(encoding="utf-8").splitlines()
                                  if line and not line.startswith("#")])
    return {ROOT / "se.toml": se_runtimes.runme_lines(ROOT), template[0]: template[1]}


def test_every_declaration_names_gits_winget_id():
    for path, entries in declarations().items():
        assert any(re.fullmatch(r"get git winget \S+", line) for line in entries), path


# The marker kern's copies of the pair still carry from when SE regenerated them; a project's copy
# is plain since SE#1768, and kern drops the line in its own package (docs/method.md "The packages").
OLD_MARKER = "se_workflows.py write"


def unmarked(text: str) -> str:
    """kern's copy of a file of the pair without the old generated marker, where it has one."""
    text = text.replace("\r\n", "\n")  # windows-parity: kern's clone checks out by kern's own attributes
    marker = generated.marker_at(text, "hash")
    if marker is None or marker.generator != OLD_MARKER:
        return text
    lines = text.split("\n")
    del lines[generated.place(text, "hash")]
    return "\n".join(lines)


def test_the_templates_pair_is_ses_byte_for_byte_and_names_no_project():
    named: set[str] = set()
    for entries in declarations().values():
        for line in entries:
            parts = line.split(None, 3)
            if parts[:1] == ["get"] and len(parts) == 4 and parts[2] == "winget":
                named.add(parts[3])
            named.update(re.findall(r"https?://\S+", line))
    for name in PAIR:
        data = (ROOT / name).read_bytes()
        # kern's copy is SE's file, with the old marker where kern still carries it.
        copy = unmarked((TEMPLATE / name).read_text(encoding="utf-8"))
        if KERN_FOLLOWS:
            assert copy == data.decode("ascii"), f"kern's template/{name}, without its marker, differs from {name}"
        else:
            assert "RUNME.conf" in copy and "RUNME.conf" not in data.decode("ascii"), (
                f"kern's template/{name} reads the RUNME.conf its template holds, and {name} se.toml")
        text = data.decode("ascii")  # ASCII, for Windows PowerShell 5.1
        assert len(text.splitlines()) <= CEILINGS[name]
        if name == "RUNME.sh":  # sh reads LF only (.gitattributes); PowerShell reads either
            assert b"\r" not in data
        # se.toml is every project's settings file, which the pair reads, not a project's name.
        for word in (r"\bse\b(?!\.toml)", r"\bSE\b", r"\bapp\b"):
            assert not re.search(word, text), f"{name} holds {word}"
        for term in named:
            assert term not in text, f"{name} names {term}, which a project's entries own"
    if not WINDOWS:
        assert os.access(ROOT / "RUNME.sh", os.X_OK) and os.access(TEMPLATE / "RUNME.sh", os.X_OK)


def test_the_template_readme_opens_with_its_description_then_getting_it_running():
    """kern's application template; SE's own README is one page, its command first
    (tests/test_readme.py)."""
    text = (TEMPLATE / "README.md").read_text(encoding="utf-8")
    first = re.search(r"(?m)^## .*$", text)
    assert first[0] == "## Getting it running"
    above = [line for line in text[:first.start()].splitlines() if line.strip() and not line.startswith("#")]
    assert above, "a description above the first section"


# RUNME.ps1, from PowerShell itself: Windows only (the Windows leg's step `RUNME from PowerShell`).
POWERSHELL = shutil.which("powershell") if WINDOWS else None


def quoted(text: str) -> str:
    return "'" + text.replace("'", "''") + "'"


def ps_box(folder: Path) -> Path:
    project = folder / "project"
    project.mkdir(parents=True)
    for name in PAIR:
        shutil.copy2(ROOT / name, project / name)
    script(project / "tool", TOOL)
    conf(project, "get git winget Git.Git", 'run "$RUNME_ROOT/tool"')
    return project


def ps(project: Path, line: str, env: dict[str, str] | None = None) -> subprocess.CompletedProcess:
    return subprocess.run([POWERSHELL, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
                           f"& {quoted(str(project / 'RUNME.ps1'))} {line}; exit $LASTEXITCODE"],
                          capture_output=True, text=True, timeout=120, cwd=project, env=env)


def ps_case_powershell_hands_every_argument_to_runme_sh_with_its_exit_code(folder: Path) -> None:
    project = ps_box(folder)
    arguments = ["plain", "with space", 'a "quote"', "it's", "", "--help", "$HOME"]
    result = ps(project, " ".join(quoted(arg) for arg in arguments), environment(TOOL_EXIT="5"))
    assert result.returncode == 5, result.stderr
    assert result.stdout.splitlines()[1:] == [f"[{arg}]" for arg in arguments]


def ps_case_powershell_drops_an_unquoted_double_dash_and_keeps_a_quoted_one(folder: Path) -> None:
    project = ps_box(folder)
    result = ps(project, "a -- b '--'", environment())
    assert result.returncode == 0, result.stderr
    assert result.stdout.splitlines()[1:] == ["[a]", "[b]", "[--]"]


def ps_case_powershell_without_gits_bash_or_winget_prints_one_line_and_exits_1(folder: Path) -> None:
    project = ps_box(folder)
    empty = folder / "empty"
    empty.mkdir()
    system = Path(os.environ.get("SystemRoot", r"C:\Windows")) / "System32"
    env = environment(path=[system, system / "WindowsPowerShell" / "v1.0"], ProgramW6432=empty, ProgramFiles=empty,
                      LOCALAPPDATA=empty, **{"ProgramFiles(x86)": empty})
    result = ps(project, "a", env)
    assert result.returncode == 1
    lines = [line for line in result.stderr.splitlines() if line.strip()]
    assert lines == ["RUNME: install Git for Windows, then run RUNME again: RUNME runs in the bash Git ships"]


PS_CASES = [value for name, value in list(globals().items()) if name.startswith("ps_case_")]


@pytest.mark.skipif(POWERSHELL is None, reason="RUNME.ps1 runs where Windows PowerShell is")
@pytest.mark.spawns("entry: RUNME.ps1")
def test_runme_ps1_from_powershell_hands_every_argument_to_runme_sh(tmp_path):
    """RUNME.ps1's one entry-point test, from PowerShell itself: every case above, each in a folder
    of its own (the Windows leg)."""
    assert PS_CASES
    for case in PS_CASES:
        folder = tmp_path / case.__name__.removeprefix("ps_case_")[:40]
        try:
            case(folder)
        except AssertionError as failed:
            raise AssertionError(f"{case.__name__}: {failed}") from failed
