"""Fail if gofmt lists files, rather than interpreting its exit0 as clean."""
import subprocess,sys
from environment import ROOT
p=subprocess.run(['gofmt','-l','.'],cwd=ROOT/'backend',capture_output=True);sys.stdout.buffer.write(p.stdout);sys.stderr.buffer.write(p.stderr);sys.exit(1 if p.returncode or p.stdout.strip() else 0)
