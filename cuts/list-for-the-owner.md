# For the owner: what we did not cut

- **The code of a template module.** `se trust` gives a hash, `se.yaml` keeps it, and `Registry.Code` would check it. But no program ever loads such code. Take the
  three away until a module brings code? A project that wrote a trust into `se.yaml` would lose nothing today.
- **Templates of a company from a Git address.** SE refuses each address and asks for a local folder. The entry `remote` in `se.yaml` does nothing else.
- **Two ways to build a template on another one.** A template of SE names its `ancestry`, and one of a project says `extends`. One way would do, but each project template would change.
