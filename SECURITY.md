# Security

Please do not open a public issue for a vulnerability.
[Report it privately](https://github.com/Shrinivas2708/gotsx/security/advisories/new) with the
version, the impact and steps to reproduce it.

This is a volunteer project. We aim to reply within a week, and will credit you in the advisory
unless you ask us not to.

## Supported versions

Until v1, only the latest release gets fixes. There is no release yet.

## What counts

- Props or text that end up as unescaped HTML in a compiled page
- Server code or data that leaks into the browser bundle
- Data from one request that reaches another

Pages and Go code are trusted input: gotsx does not sandbox them.
