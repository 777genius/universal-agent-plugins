"""Independent reference/observation facts; never an acceptance exception."""
import json
from pathlib import Path
import re

_NATIVE = (".kimi-code/cache/native/2.3.2/win32-x64/"
           "c4a3e3aacbe6caed41a755721206349b8a014dff336ffdd87575c0799e2ac742/"
           "node_modules/@mariozechner/clipboard-win32-x64-msvc/clipboard.win32-x64-msvc.node")
_WEB = (".kimi-code/cache/web/2.3.2/win32-x64/"
        "50bfa5816a16f04c8967b17ad519d531068128c4d2b229ff09a37f2a29af172b/dist-web/assets/")
PATHS = (_NATIVE, _WEB + "index-8y9QBU_r.js", _WEB + "NotoSansSC_wght_-BkPpiACN.woff2")
MAX_ASSET_BYTES = 16 << 20  # Only these three embedded vendor members, not the residual scan.


def sha256_value(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def eligible(target, kind, platform, architecture, version):
    # Evidence-only routing, never permission to admit Windows repeat/removal.
    return ((target, kind, platform, architecture) == ("kimi", "skill", "win32", "AMD64")
            and isinstance(version, dict) and type(version.get("exit_code")) is int
            and version == {"status": "reported", "value": "2.3.2", "exit_code": 0})


def reference_script():
    # The pinned vendor's own SEA build embeds both manifests and raw members.
    # Its native smoke test exercises __plugin_run_node; no cache is consulted.
    return "const paths = " + json.dumps(PATHS) + ";\n" + r'''
import { isSea, getRawAsset } from 'node:sea';
import { createHash } from 'node:crypto';
const sha = bytes => createHash('sha256').update(bytes).digest('hex');
const requireFact = condition => { if (!condition) throw new Error('vendor reference refused'); };
requireFact(isSea());
const files = paths.map(path => {
  const [, , group, , target, manifestHash, ...leaf] = path.split('/');
  const raw = Buffer.from(getRawAsset(`${group}/${target}/manifest.json`));
  requireFact(raw.length <= (1 << 20));
  const manifest = JSON.parse(raw.toString('utf8'));
  requireFact(manifest.target === target && sha(JSON.stringify(manifest)) === manifestHash);
  const native = group === 'native';
  requireFact(native ? manifest.version === 2 : manifest.version === 1 && manifest.root === 'dist-web');
  const entries = native ? manifest.packages.flatMap(pkg => pkg.files) : manifest.files;
  const relative = (native ? leaf : leaf.slice(1)).join('/');
  const key = `${group}/${target}/${leaf.join('/')}`;
  const members = entries.filter(entry => entry.relativePath === relative && entry.assetKey === key);
  requireFact(members.length === 1);
  const bytes = Buffer.from(getRawAsset(key));
  requireFact(bytes.length > (1 << 20) && bytes.length <= (16 << 20));
  const digest = sha(bytes);
  requireFact(digest === members[0].sha256);
  return {path, size_bytes: bytes.length, sha256: digest};
});
console.log(JSON.stringify({files}));
'''


def validated_reference(document):
    if not isinstance(document, dict) or set(document) != {"files"}:
        return None
    files = document["files"]
    if not isinstance(files, list) or len(files) != len(PATHS):
        return None
    for expected, row in zip(PATHS, files):
        if (not isinstance(row, dict) or set(row) != {"path", "size_bytes", "sha256"}
                or row["path"] != expected or type(row["size_bytes"]) is not int
                or not (1 << 20) < row["size_bytes"] <= MAX_ASSET_BYTES
                or not sha256_value(row["sha256"])):
            return None
    return files


def capture(binary, case_root, env, call, digest, source, report):
    """Use only the isolated, workflow-verified executable and owned command seam."""
    refused = {"status": "reference-unavailable"}
    if not eligible(*(report.get(field) for field in ("target", "kind", "platform", "architecture", "client_version"))):
        return refused
    if not isinstance(source, dict) or not all(
            source.get(field) == report.get(field) and report.get(field)
            for field in ("github_sha", "pr_head_sha", "github_run_id", "fixture_sha256", "platform", "architecture", "target")):
        return refused
    provenance = source.get("kimi_windows_provenance")
    if (not isinstance(provenance, dict) or source.get("client_version_pin") != "2.3.2"
            or provenance.get("version") != "@moonshot-ai/kimi-code@2.3.2"
            or provenance.get("archive") != "kimi-code-win32-x64.zip"
            or not isinstance(provenance.get("archive_integrity"), str)
            or not provenance["archive_integrity"].startswith("sha256:")
            or not sha256_value(provenance["archive_integrity"][7:])
            or not sha256_value(provenance.get("binary_sha256"))):
        return refused
    expected = provenance["binary_sha256"]
    if digest(Path(binary)) != expected:
        return refused
    script = case_root / "kimi-cache-reference.mjs"
    try:
        with script.open("x", encoding="utf-8") as stream:
            stream.write(reference_script())
    except OSError:
        return refused
    result = call([str(binary), "__plugin_run_node", str(script)],
                  {**env, "KIMI_PLUGIN_ROOT": str(case_root)}, case_root,
                  timeout=25, capture_full=True)
    # Do not catch command-custody failures: the caller retains the owned root.
    if (type(result.get("exit_code")) is not int or result["exit_code"] != 0
            or result.get("timeout") is not False or digest(Path(binary)) != expected):
        return refused
    files = validated_reference(result.get("_json"))
    if files is None:
        return refused
    return {"status": "embedded-reference-observed", "binary_sha256": expected, "files": files}


def observe(snapshot):
    """Retain only held-file snapshot digests for the three exact paths."""
    rows = []
    for path in PATHS:
        matches = [value for key, value in snapshot.items()
                   if key.replace("\\", "/") == path]
        rows.append({"path": path, "sha256": matches[0]
                     if len(matches) == 1 and sha256_value(matches[0]) else None})
    return rows
