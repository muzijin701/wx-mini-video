# Domain Documentation Guide

[简体中文](domain.md)

This repository uses a single-context domain documentation layout. Before exploring code or proposing design changes, read in order:

1. Root [GLOSSARY.en.md](../../GLOSSARY.en.md): canonical domain terms and avoided synonyms.
2. [Architecture & Maintenance Guide](../architecture.en.md): module boundaries, configuration, logging, and certificate lifecycle.
3. [docs/adr/](../adr/): Architecture Decision Records relevant to your change.

## Rules

- Use canonical terms from `GLOSSARY.en.md` in issue titles, proposals, tests, and docs instead of drifting to synonyms.
- Keep implementation details out of `GLOSSARY.en.md`; record implementation and config details in [Architecture & Maintenance Guide](../architecture.en.md) or ADRs.
- Create an ADR only when a decision is hard to reverse, surprising without context, and the result of a real trade-off; mark superseding relationships explicitly.
- Keep Chinese `.md` and English `.en.md` counterparts in sync.
