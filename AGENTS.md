# wechat-local fork guidance

This fork is authorized to diverge from upstream security and installation defaults.
Build with `python3 scripts/build-local.py`; install with `--install`.
Do not use upstream installers, remote-script updates, or stored sudo passwords.
The public CLI defaults to the local policy; upstream regression tests explicitly
select the upstream profile inside TestMain. New policy tests exercise local mode.
Run tests with synthetic fixture data, never the real user Keychain or account.
Vendored helper source is under local/wxkey with its own Go module and license.
Only a human manually authorizes helper bootstrap via sudo in a local terminal.
Never print or commit keys, configs, user messages, binaries, or build artifacts.
User-visible operational instructions are in README.md. Historical upstream
instructions are reference material under docs/UPSTREAM_AGENT_GUIDE.md.
