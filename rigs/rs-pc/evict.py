import os,sys
for r in sys.argv[1:]:
  for d,_,fs in os.walk(r):
    for f in fs:
      try:
        h=os.open(os.path.join(d,f),os.O_RDONLY); os.posix_fadvise(h,0,0,4); os.close(h)
      except OSError: pass
