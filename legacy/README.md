# Legacy upstream build metadata

The package.json and package-lock.json in this directory preserve the original h5ai 0.30.0 build metadata. The PHP/frontend source remains under src, and upstream commits remain in Git history.

These legacy files are not installed, executed, embedded, or copied into the new container. The root package.json builds only the new frontend under web. The original build metadata is preserved for reference and should not be used for the Go rewrite.
