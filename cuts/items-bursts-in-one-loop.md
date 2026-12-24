# The changes of the files are taken in one place

- **What is different:** the watcher took a change in two loops, and a waiting ask had a list of its own in the second. Now one loop takes what
  is queued, and reads the burst when nothing is left. The paths of a burst, of Git and of the index go through one function.
- **The options** of the element and of its watcher named the same six things twice. The watcher takes those of the element now.
- **For whom:** nobody notices it. The place of an ask that waited with no watcher is given back now; it was kept for good.
- **After lost events** a followed file that is as committed again counts as changed at once. That is what the readers need.
- **The harm it prevents:** the index falls behind the files, or reads each file many times.
- **The one rule:** what is queued when the timer fires belongs to its burst, and an ask ends the burst now.
- **What is lost:** nothing. `TestBurstDerivesOnce`, `TestFreshSeesTheLastWrite` and `TestLostEventsRescan` hold it.
- **How it comes back:** revert `watch.go`.
