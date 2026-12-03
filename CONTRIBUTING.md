# Contributing to isitpq.com

Every page on the site comes from one YAML file in `data/entries/`.
The file name is the URL: `data/entries/openssl.yaml` becomes <https://isitpq.com/openssl/>.

## Add or update an entry

1. Copy the template below to `data/entries/<name>.yaml`.
   Names are lowercase letters, digits, `.` and `-` (`github.com`, `googlechrome`).
2. Fill it in. Cite a primary source (release notes, changelog, vendor post) for every claim.
   To check a server, run [`tools/pqprobe`](tools/pqprobe/) against it.
3. Run `npm run validate` (or let CI run it) and open a pull request.

Editors with the YAML language server (VS Code YAML extension, Neovim `yamlls`, JetBrains)
validate and autocomplete against the schema through the first-line comment.

```yaml
# yaml-language-server: $schema=../../schemas/entry.v1.schema.json
schema_version: 1
name: Example Server
kind:
  tool # application, browser, cloud-service, hardware, language, library,
  # operating-system, protocol, service, tool
vendor: Example Inc. # optional
homepage: https://example.org/
aliases: [example] # optional: extra URLs that redirect here
depends_on: [openssl] # optional: entries whose PQ support this one inherits
summary: >- # optional, Markdown
  One or two sentences for the top of the page.
last_verified: "2026-12-03"
components:
  - id: tls
    name: TLS
    description: optional, Markdown
    aspects:
      - type: confidentiality
        status: supported
        default: true
        since: "2.4.0" # quote versions
        since_date: "2025-06"
        algorithms: [X25519MLKEM768]
        conditions: Only on Linux builds. # optional, one line
        notes: | # optional, Markdown
          Details.
        history: # optional, oldest first
          - version: "2.3.0"
            note: Experimental support behind a flag.
        sources:
          - title: Example 2.4.0 release notes
            url: https://example.org/releases/2.4.0
      - type: authentication
        status: none
```

## What counts as post-quantum

- Post-quantum and hybrid (post-quantum plus classical) algorithms count as post-quantum:
  ML-KEM, ML-DSA, SLH-DSA, `X25519MLKEM768`, `sntrup761x25519-sha512` and so on.
- Symmetric cryptography counts as quantum-safe, including AES-128: AES, ChaCha20, SHA-2,
  SHA-3 and HMAC. A webhook signed with HMAC-SHA256 is post-quantum authentication.
- Classical public-key cryptography does not: RSA, finite-field Diffie-Hellman, ECDH,
  ECDSA, EdDSA.

## The model

An entry has one or more **components**: parts of a product that are deployed or
configured separately. A library usually has one (`tls`). A service like `github.com`
has several (`website`, `api`, `git-https`, `git-ssh`). Each component lists **aspects**:

| `type`            | Meaning                                                                                                                                                                          |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `confidentiality` | Keeping data secret: key exchange or KEMs in protocols (TLS, QUIC, SSH, ...) and public-key encryption of data (HPKE, age, OpenPGP). Protects against harvest-now-decrypt-later. |
| `authentication`  | Everything built on signatures or other public-key authentication: certificates, host and user keys, signed tokens (JWT), commit, package and firmware signatures.               |

| `status`         | Shown as     | Meaning                                                                                       |
| ---------------- | ------------ | --------------------------------------------------------------------------------------------- |
| `supported`      | Yes / Opt-in | PQ or hybrid PQ is implemented. `default: true` gives "Yes", `default: false` gives "Opt-in". |
| `partial`        | Partial      | Only some platforms, regions, builds or code paths.                                           |
| `planned`        | Planned      | Announced or in development (needs a source).                                                 |
| `none`           | No           | Classical cryptography only.                                                                  |
| `unknown`        | Unknown      | Nobody has checked yet.                                                                       |
| `not-applicable` | N/A          | The aspect does not apply.                                                                    |

`supported` and `partial` require `default` and at least one source. Do not write
`status: yes` or `no`: YAML reads those as booleans and validation rejects them.

Keep `notes` for things that matter to a reader deciding whether they are protected:
caveats, limits, deprecations, and what they must change. Leave out test commands,
how you checked, and anything the status, `since` or `algorithms` already say.

`since` is the first version in which the status holds. For `default: true` it is
the first version where PQ is on by default. Record earlier steps under `history`.

The page headline and the badges combine all components: an aspect is "Yes" only if
every component says "Yes".

## Schema versions

Each file states `schema_version`. The build validates a file against the schema of
the version it declares (`schemas/entry.v<N>.schema.json`) and then upgrades it in
memory to the newest version (`src/lib/migrations.ts`). Old files keep working without
edits, so a format change never needs a pull request that touches every entry.

To change the format: add `schemas/entry.v<N+1>.schema.json` (leave the old file
unchanged), register a `v<N> → v<N+1>` function in `MIGRATIONS`, bump `LATEST`, and
update the types in `src/lib/model.ts` and the pages. Adding a value to an enum or a new optional field is backward
compatible and can stay within the current version.
