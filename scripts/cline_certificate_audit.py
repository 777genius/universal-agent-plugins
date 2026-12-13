"""Preserve one pinned Cline Windows bootstrap CA bundle, never registrations.

cline@3.0.74 bin/ca-certs.cjs keeps an identical bundle untouched (252-256).
Initialize it before UAP, then require that original object and all its bytes.
The 8 MiB/8192-certificate/5-second limits are explicit refusal bounds, not a
claim about the size of an as-yet-unobserved Windows bundle. No PEM is reported.
"""
import hashlib
import os
from pathlib import Path
from runpy import run_path
import re
import ssl
import stat
import time

_FILES = run_path(str(Path(__file__).with_name('native_client_project_artifacts.py')))
MAX_BYTES = 8 << 20
MAX_CERTIFICATES = 8192
RESIDUAL = '.cline/cli-node-extra-ca-certs.pem: unscanned-too-large'
_CERTIFICATE = re.compile(rb'-----BEGIN CERTIFICATE-----\r?\n[A-Za-z0-9+/=\r\n]+-----END CERTIFICATE-----')


def require(value):
    if not value:
        raise ValueError('Cline bootstrap certificate custody is unresolved')


def directory_identity(path):
    info = path.lstat()
    require(stat.S_ISDIR(info.st_mode) and path.resolve(strict=True) == path)
    if _FILES['WINDOWS']:
        _FILES['windows_identity'](info)
    # Native initialization may add ordinary siblings; directory timestamps and
    # link counts are not stable, but original directory authority must remain.
    return (info.st_dev, info.st_ino, info.st_mode,
            getattr(info, 'st_birthtime_ns', None),
            getattr(info, 'st_file_attributes', None), getattr(info, 'st_reparse_tag', None))


class ClineCertificateAudit:
    def __init__(self, case, home, protected, probe):
        require(type(protected) is tuple and len(protected) <= 4)
        self.case = Path(case)
        require(self.case.is_absolute() and self.case.resolve(strict=True) == self.case)
        self.path = Path(home) / '.cline/cli-node-extra-ca-certs.pem'
        self.directories = {}
        self.files = {}
        self.checkpoints = 0
        self._anchor(self.path.parent)
        # Never acquire provenance from a previously existing or redirected CA.
        require(not self.path.exists() and not self.path.is_symlink())
        for path in protected:
            if path is not None:
                path = Path(path)
                self._anchor(path.parent)
                self.files[path] = self._read(path, 1 << 20)[:2]
        outcome = probe()
        require(type(outcome.get('exit_code')) is int and outcome['exit_code'] == 0
                and outcome.get('timeout') is False
                and outcome.get('stdout_full', '').strip() == '3.0.74')
        self._guard_foreign()
        info, digest, body = self._read(self.path, MAX_BYTES)
        certificates, end = 0, 0
        for match in _CERTIFICATE.finditer(body):
            require(not body[end:match.start()].strip())
            end = match.end()
            certificates += 1
            require(certificates <= MAX_CERTIFICATES)
        require(certificates > 0 and not body[end:].strip())
        # Parse actual X.509 certificates; a PEM-looking arbitrary payload does
        # not become vendor material merely by matching a filename/marker.
        context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        context.load_verify_locations(cadata=body.decode('ascii'))
        self.files[self.path] = (info, digest)
        self.evidence = {'status': 'captured-before-uap', 'native_version': '3.0.74',
                         'path': '.cline/cli-node-extra-ca-certs.pem',
                         'bytes': len(body), 'sha256': digest, 'certificates': certificates,
                         'max_bytes': MAX_BYTES, 'max_certificates': MAX_CERTIFICATES,
                         'checkpoints': 0}
        self.guard()

    def _anchor(self, path):
        require(path.is_relative_to(self.case))
        for directory in (self.case, *reversed(path.relative_to(self.case).parents), path):
            directory = directory if directory.is_absolute() else self.case / directory
            self.directories.setdefault(directory, directory_identity(directory))
        self._guard_directories()

    def _guard_directories(self):
        for path, original in self.directories.items():
            require(directory_identity(path) == original)

    def _read(self, path, limit):
        deadline = time.monotonic() + 5
        self._guard_directories()
        before = path.lstat()
        require(stat.S_ISREG(before.st_mode) and before.st_nlink == 1
                and 0 < before.st_size <= limit)
        descriptor = _FILES['open_member'](path)
        try:
            held = os.fstat(descriptor)
            require(_FILES['same_opened'](before, held, path=path))
            chunks, size = [], 0
            while True:
                require(time.monotonic() < deadline)
                block = os.read(descriptor, min(65536, before.st_size - size + 1))
                if not block:
                    break
                chunks.append(block)
                size += len(block)
                require(size <= before.st_size)
            require(size == before.st_size
                    and _FILES['identity'](held) == _FILES['identity'](os.fstat(descriptor)))
        finally:
            os.close(descriptor)
        require(_FILES['identity'](before) == _FILES['identity'](path.lstat()))
        self._guard_directories()
        body = b''.join(chunks)
        return _FILES['identity'](before), hashlib.sha256(body).hexdigest(), body

    def _guard_foreign(self):
        for path, original in self.files.items():
            current = self._read(path, MAX_BYTES if path == self.path else 1 << 20)
            require(current[:2] == original)

    def guard(self):
        self._guard_foreign()
        self.checkpoints += 1
        self.evidence['checkpoints'] = self.checkpoints

    def finish(self, residuals):
        self.guard()
        verified = residuals == [RESIDUAL]
        self.evidence['status'] = ('verified-bootstrap-retention-at-checkpoint'
                                   if verified else 'unqualified-residual-set')
        return verified
