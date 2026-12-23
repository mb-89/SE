# #2574 Release confirmation page: closing sentence

Closed as not planned: a release is confirmed by the bless of its issue, for exactly the commit that the issue names, also from a
cloud session. This answers OP1. Without the flow tool, `se release` asks y/N in your own terminal, as today. F15.e
stays, and #2962 gives it the new words. One find of this design still holds and goes into the issue that builds the release by
an issue: the check runs again on that commit before the push, and an open warning, error or critical finding stops the
release. OP2, OP3 and OP4 fall away with the page.
