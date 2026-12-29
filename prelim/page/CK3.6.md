Provisional CK3.6 #2916: Tests that create file links count as errors

What the person sees: A test that creates a link to a file is now an error. Windows does not allow such links to a normal user, so the test would fail there. Tests that did this before only give a warning.

Theme Tests and checks: CK3.6
