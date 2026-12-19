- **Process sweeping inside Linux user namespaces** now reads tagged processes
  through the runner's host-namespace wrapper so restarted runners stop
  leftover processes from earlier runs.
