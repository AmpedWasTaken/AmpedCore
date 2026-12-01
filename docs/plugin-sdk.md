# Plugin API v1

The public Go contract lives in pkg/plugin. A trusted extension implements Describe and Run and is registered by the host. The manifest in examples/plugins/doctor illustrates metadata. Manifest validation is separate from loading and never executes code.

This version does not install or launch external binaries. Future external extensions need explicit trust, capability limits, bounded messages, lifecycle management and platform-specific isolation. Go interfaces and subprocesses alone are not security boundaries.

Keep module work cancellable, return concise summaries, and do not put credentials or unredacted target data into errors or results.
