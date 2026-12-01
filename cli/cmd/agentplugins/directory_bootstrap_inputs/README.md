# Release-bound Directory bootstrap inputs

Stable release validation requires three exact files in this directory:

- `snapshot.json`: signed Directory sequence 49 from publication run
  `44772997184`, digest
  `sha256:f54f905f55d05477ee01ae6028a8d32e10b8b8db58784f81f624642ae71f2452`;
- `envelope.json`: its byte-exact detached Ed25519 envelope from immutable
  protected ledger snapshot sequence 49 (signed 2026-11-20), using
  `uap-directory-2026-11`, which is already compiled as the next production key;
- `trusted-keys.json`: the reviewed schema-1 trust document containing the
  existing current and next production keys, with digest
  `sha256:21626f05a1ef4373881a5dc17964de3c4deb6ebbc43356200a02844170c7a0fb`.

The exact snapshot and envelope come from
[`directory-publication-schema-1-sequence-00000000000000000049`](https://github.com/777genius/universal-agent-plugins-registry/tree/d3c441ab4fea5f2d003dbdc518d1ee9de333dab9/registry/schemas/1/snapshots)
at signed ledger commit `d3c441ab4fea5f2d003dbdc518d1ee9de333dab9`.
The trust document is pinned to registry source
[`4ed531ec60201c98e5434e8c77362fa3dbae0c93`](https://github.com/777genius/universal-agent-plugins-registry/blob/4ed531ec60201c98e5434e8c77362fa3dbae0c93/registry/publication/trusted-keys.json).
The original signing run later failed its released-CLI compatibility gate;
[promotion run `44840319038`, attempt 1](https://github.com/777genius/universal-agent-plugins-registry/actions/runs/44840319038)
successfully authenticated these same bytes, passed compatibility and catalog
readiness, and deployed them with protected promotion approval. The production
marker resolves to materialized commit `d9c626485819c1fb9f8321a713bc2907e62648e8`.
The signed validity window is `[2026-11-20T17:33:37Z, 2026-12-20T17:33:37Z)`.

Do not edit or reserialize these files. From `cli`, reproduce the
compiled Go bootstrap only from these publication-ledger artifacts:

```sh
go run ./cmd/agentplugins/bootstrapgen \
  -snapshot cmd/agentplugins/directory_bootstrap_inputs/snapshot.json \
  -envelope cmd/agentplugins/directory_bootstrap_inputs/envelope.json \
  -trust cmd/agentplugins/directory_bootstrap_inputs/trusted-keys.json \
  -expected-key-id uap-directory-2026-11 \
  -expected-public-key k0F0ZlRXsgUa3+OMOUle6GdpihXUUcHI+42wNeuGAMc= \
  -output cmd/agentplugins/directory_bootstrap_generated.go
```

The stable workflow reruns the same verification, checks byte-for-byte source
reproducibility, and rejects a snapshot that is not valid at release time.
