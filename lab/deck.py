import subprocess, os
os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), "deck"))
subprocess.run(["go", "version"]); subprocess.run(["go", "run", "main.go"])
