# Brief

Discover the standards for help command formats, layouts and features across:

- Applications such as docker, go and kubectl.
- Go CLI packages such as Cobra and urfave/cli.
- CLI ecosystems in other languages, such as Rust and Zig.

Report what is common, where they differ, and which features stand out. Make no recommendation to build anything.

## Added scope (Mike, 2026-11-19)

After reading the findings, Mike asked for one more section. It sets out one option for configuring go-cliutil's help, covering each relevant survey section except template functions and prior art. It includes sample output for every kind of template needed to cover the full range of help output. The aim is for go-cliutil to become the most feature-rich Go CLI library, so the option should not skimp on features. The section is input to E-2541, not a decision.
