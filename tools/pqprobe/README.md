# pqprobe

Tests endpoints for post-quantum cryptography and reports, in the registry's terms:

- **Confidentiality.** For TLS: the key exchange group a client that offers both PQ and
  classical groups negotiates, and which PQ groups (`X25519MLKEM768`, `SecP256r1MLKEM768`,
  `SecP384r1MLKEM1024`, `MLKEM1024`) the server accepts when offered alone. For SSH: the
  key exchange methods in the server's KEXINIT, and the one an OpenSSH 10 client negotiates.
- **Authentication.** The certificate's public key and signature algorithms (ML-DSA is
  recognized), SSH host key algorithms, and, for HTTPS origins that are OpenID Connect
  issuers, the algorithms of the keys that sign their tokens.

```sh
cd tools/pqprobe
go run . https://github.com git@github.com:owner/repo https://token.actions.githubusercontent.com
go run . -json example.org mail.example.org:993 ssh://example.org:2222
```

Requires Go 1.27 or later (the dev shell provides it).

## What a probe cannot see

A probe sees only what a server shows an anonymous client. Check the service's
documentation for:

- **API authentication**: bearer tokens are symmetric secrets, but many APIs also use
  public-key signatures, e.g. app JWTs signed with RS256, signed webhooks, or mTLS.
- **SSH user keys**: the key types a server accepts for users are only listed after key
  exchange, in the encrypted `server-sig-algs` extension.
- **HTTP/3**: QUIC is not probed. The tool reports when `Alt-Svc` advertises it.
- **Server preference**: a server may accept a PQ group yet pick a classical one when the
  client offers both. The tool reports this as `not-preferred`.

The probe honors `HTTPS_PROXY`. A proxy that intercepts TLS replaces the server's
certificate and key exchange with its own; the output prints the certificate issuer so
you can tell.
