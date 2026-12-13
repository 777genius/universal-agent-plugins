"""Exact native Claude cache custody at removal; never writer-closure evidence."""
import hashlib
import json
import os
from pathlib import Path
import re
from runpy import run_path
import stat
import sys
import time

_FILES = run_path(str(Path(__file__).with_name('native_client_project_artifacts.py')))
MAX_FILES, MAX_FILE_BYTES, MAX_TREE_BYTES, MAX_DEPTH = 10000, 64 << 20, 256 << 20, 64
_DARWIN = (run_path(str(Path(__file__).with_name('claude_darwin_metadata.py')))
           if sys.platform == 'darwin' else None)

_WINDOWS = (run_path(str(Path(__file__).with_name('claude_windows_cache_custody.py')))
            if sys.platform == 'win32' else None)


def metadata(fd):
    if _DARWIN is not None:
        _DARWIN['check'](fd)


def require(value, message='Claude cache retirement authority is unresolved'):
    if not value:
        raise ValueError(message)


def ordinary(path):
    info = path.lstat()
    require(stat.S_ISDIR(info.st_mode) and path.resolve(strict=True) == path)
    return info


def open_directory(path, *, metadata_checker=None):
    check_metadata = metadata if metadata_checker is None else metadata_checker
    before = ordinary(path)
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        require(os.path.samestat(before, os.fstat(fd)))
        check_metadata(fd)
        require(os.path.samestat(before, os.fstat(fd)))
        return fd
    except BaseException:
        os.close(fd)
        raise


def named_directory(path, fd, *, metadata_checker=None):
    check_metadata = metadata if metadata_checker is None else metadata_checker
    require(os.path.samestat(ordinary(path), os.fstat(fd)))
    check_metadata(fd)
    require(os.path.samestat(ordinary(path), os.fstat(fd)))


def file_digest(fd, expected, budget):
    """Hash the held file within the caller's size and shared time bounds."""
    require(stat.S_ISREG(expected.st_mode) and expected.st_nlink == 1
            and 0 <= expected.st_size <= MAX_FILE_BYTES)
    digest, consumed = hashlib.sha256(), 0
    while True:
        budget()
        block = os.read(fd, min(262144, expected.st_size - consumed + 1))
        if not block:
            break
        consumed += len(block)
        require(consumed <= expected.st_size)
        digest.update(block)
    require(consumed == expected.st_size
            and _FILES['identity'](expected) == _FILES['identity'](os.fstat(fd)))
    return digest.hexdigest()


def tree(fd, *, deadline=None, deadline_message='Claude cache retirement authority is unresolved',
         full_facts=False, metadata_checker=None):
    """Hash one descriptor-rooted tree under the caller's existing total deadline.

    Retirement compares the same cache across its authorized rename and marker
    creation, so its established tuple contract excludes directory timestamps
    and file ctime. Full custody frames opt into those additional facts when
    no such transition is allowed. Both callers retain the same bounded reads
    and descriptor identity checks.
    """
    check_metadata = metadata if metadata_checker is None else metadata_checker
    result, files, total = {}, 0, 0
    if deadline is None:
        deadline = time.monotonic() + 5

    def budget():
        require(time.monotonic() < deadline, deadline_message)

    def names(directory):
        found = []
        with os.scandir(directory) as entries:
            for entry in entries:
                budget()
                found.append(entry.name)
                require(len(found) <= MAX_FILES)
        return sorted(found)

    def directory_facts(info):
        stable = (info.st_mode, info.st_dev, info.st_ino, info.st_uid, info.st_gid)
        return stable + ((info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)
                         if full_facts else ())

    def visit(directory, relative, depth):
        nonlocal files, total
        budget()
        require(depth <= MAX_DEPTH and len(result) <= MAX_FILES)
        info = os.fstat(directory)
        check_metadata(directory)
        result[relative] = ('dir', *directory_facts(info))
        before_names = names(directory)
        for name in before_names:
            budget()
            child = relative + '/' + name if relative else name
            require(len(result) < MAX_FILES and len(Path(child).parts) <= MAX_DEPTH)
            before = os.stat(name, dir_fd=directory, follow_symlinks=False)
            require(stat.S_ISDIR(before.st_mode) or stat.S_ISREG(before.st_mode))
            # Same explicit exclusions as rejectClaudeCacheExcludedEntries;
            # excluded package bytes never acquire ownership by snapshot equality.
            require(not (stat.S_ISDIR(before.st_mode) and name == '.git')
                    and not (stat.S_ISREG(before.st_mode)
                             and name in ('.uap-integrations.lock', '.plugin-kit-ai.lock')))
            flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | getattr(os, 'O_CLOEXEC', 0)
            child_fd = os.open(name, flags | (os.O_DIRECTORY if stat.S_ISDIR(before.st_mode) else 0),
                               dir_fd=directory)
            try:
                held = os.fstat(child_fd)
                require(_FILES['same_opened'](before, held))
                check_metadata(child_fd)
                if stat.S_ISDIR(before.st_mode):
                    visit(child_fd, child, depth + 1)
                else:
                    files += 1
                    total += before.st_size
                    require(files <= MAX_FILES and before.st_nlink == 1
                            and 0 <= before.st_size <= MAX_FILE_BYTES and total <= MAX_TREE_BYTES)
                    digest = file_digest(child_fd, held, budget)
                    result[child] = ('file', before.st_mode, before.st_dev, before.st_ino,
                                     before.st_nlink, before.st_size, before.st_mtime_ns,
                                     before.st_uid, before.st_gid)
                    if full_facts:
                        result[child] += (before.st_ctime_ns,)
                    result[child] += (digest,)
                check_metadata(child_fd)
                require(_FILES['identity'](before) == _FILES['identity'](
                    os.stat(name, dir_fd=directory, follow_symlinks=False)))
            finally:
                os.close(child_fd)
        require(names(directory) == before_names)
        check_metadata(directory)
        budget()

    visit(fd, '', 0)
    return result, files, total


def verify_tree(fd, observed, *, deadline, deadline_message='Windsurf custody frame deadline'):
    """Recheck the complete namespace, metadata and bytes under one deadline."""
    require(type(observed) is dict and 0 < len(observed) <= MAX_FILES,
            'Windsurf custody snapshot is invalid')

    def budget():
        require(time.monotonic() < deadline, deadline_message)

    def names(directory):
        found = []
        with os.scandir(directory) as entries:
            for entry in entries:
                budget()
                found.append(entry.name)
                require(len(found) <= MAX_FILES, 'Windsurf custody directory exceeds entry bound')
        return sorted(found)

    def directory_facts(info):
        return (info.st_mode, info.st_dev, info.st_ino, info.st_uid, info.st_gid,
                info.st_nlink, info.st_size, info.st_mtime_ns, info.st_ctime_ns)

    def file_facts(info):
        return (info.st_mode, info.st_dev, info.st_ino, info.st_nlink, info.st_size,
                info.st_mtime_ns, info.st_uid, info.st_gid, info.st_ctime_ns)

    children = {'': []}
    for relative, row in observed.items():
        require(type(relative) is str and type(row) is tuple and bool(row),
                'Windsurf custody snapshot is invalid')
        if not relative:
            require(row[0] == 'dir', 'Windsurf custody root is not a directory')
            continue
        parts = relative.split('/')
        require(all(part not in ('', '.', '..') for part in parts),
                'Windsurf custody snapshot has a noncanonical path')
        parent = '/'.join(parts[:-1])
        children.setdefault(parent, []).append(parts[-1])
    for parent, values in children.items():
        require(parent == '' or (parent in observed and observed[parent][0] == 'dir'),
                'Windsurf custody snapshot has a non-directory parent')
        values.sort()

    seen, files, total = set(), 0, 0

    def visit(directory, relative, depth):
        nonlocal files, total
        budget()
        require(depth <= MAX_DEPTH, 'Windsurf custody tree exceeds depth bound')
        row = observed.get(relative)
        require(type(row) is tuple and row[0] == 'dir'
                and directory_facts(os.fstat(directory)) == row[1:],
                'Windsurf custody directory changed after hashing')
        metadata(directory)
        expected = children.get(relative, [])
        require(names(directory) == expected,
                'Windsurf custody directory entries changed after hashing')
        for name in expected:
            budget()
            child = relative + '/' + name if relative else name
            child_row = observed.get(child)
            require(type(child_row) is tuple and child_row[0] in ('dir', 'file'),
                    'Windsurf custody child is missing from the captured tree')
            before = os.stat(name, dir_fd=directory, follow_symlinks=False)
            if child_row[0] == 'dir':
                require(directory_facts(before) == child_row[1:],
                        'Windsurf custody directory changed after hashing')
                flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_DIRECTORY | getattr(os, 'O_CLOEXEC', 0)
                child_fd = os.open(name, flags, dir_fd=directory)
                try:
                    held = os.fstat(child_fd)
                    require(_FILES['same_opened'](before, held)
                            and directory_facts(held) == child_row[1:],
                            'Windsurf custody directory identity changed')
                    metadata(child_fd)
                    visit(child_fd, child, depth + 1)
                    metadata(child_fd)
                    after = os.stat(name, dir_fd=directory, follow_symlinks=False)
                    require(directory_facts(after) == child_row[1:],
                            'Windsurf custody directory changed during verification')
                finally:
                    os.close(child_fd)
            else:
                files += 1
                total += before.st_size
                require(stat.S_ISREG(before.st_mode) and file_facts(before) == child_row[1:-1]
                        and files <= MAX_FILES and before.st_nlink == 1
                        and 0 <= before.st_size <= MAX_FILE_BYTES and total <= MAX_TREE_BYTES,
                        'Windsurf custody file changed after hashing')
                flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | getattr(os, 'O_CLOEXEC', 0)
                child_fd = os.open(name, flags, dir_fd=directory)
                try:
                    held = os.fstat(child_fd)
                    require(file_facts(held) == child_row[1:-1],
                            'Windsurf custody file identity changed during verification')
                    metadata(child_fd)
                    require(file_digest(child_fd, held, budget) == child_row[-1],
                            'Windsurf custody file bytes changed after hashing')
                    metadata(child_fd)
                    after = os.stat(name, dir_fd=directory, follow_symlinks=False)
                    require(file_facts(os.fstat(child_fd)) == file_facts(after) == child_row[1:-1],
                            'Windsurf custody file changed during verification')
                finally:
                    os.close(child_fd)
            seen.add(child)
        require(names(directory) == expected,
                'Windsurf custody directory entries changed during verification')
        metadata(directory)
        require(directory_facts(os.fstat(directory)) == row[1:],
                'Windsurf custody directory changed during verification')
        budget()

    visit(fd, '', 0)
    require(seen == set(observed) - {''}, 'Windsurf custody namespace differs from captured tree')
    return True

def content(snapshot):
    return {path: (row[0], bool(row[1] & 0o111), row[5], row[-1]) if row[0] == 'file'
            else ('dir',) for path, row in snapshot.items()}



def same_json(left, right):
    # Python equality conflates True/1 and False/0 inside foreign documents.
    def canonical(value):
        return json.dumps(value, sort_keys=True, separators=(',', ':'), allow_nan=False)
    return canonical(left) == canonical(right)


def entries(fd):
    result = {}
    with os.scandir(fd) as children:
        for entry in children:
            require(len(result) < MAX_FILES)
            info = entry.stat(follow_symlinks=False)
            require(stat.S_ISDIR(info.st_mode))
            result[entry.name] = (info.st_mode, info.st_dev, info.st_ino)
    return result


def retirement_diagnostic(error):
    """Locate an authored refusal without exporting traceback contents."""
    unavailable = {"site": "unavailable"}
    try:
        directory = Path(__file__).parent
        authored = {
            str(directory / "claude_cache_retirement_audit.py"): "claude-cache-retirement",
            str(directory / "claude_windows_cache_custody.py"): "claude-windows-cache-custody",
            str(directory / "gemini_windows_custody.py"): "gemini-windows-custody",
        }
        presence = (_DARWIN["presence_diagnostic"](error) if _DARWIN is not None else None)
        current, selected = error.__traceback__, unavailable
        for _ in range(64):
            if current is None:
                return dict(selected, **presence) if presence is not None else selected
            code = current.tb_frame.f_code
            module = authored.get(code.co_filename)
            line = current.tb_lineno
            if (module is not None and code.co_name not in ("require", "_refuse")
                    and type(line) is int and line > 0):
                selected = {"module": module, "line": line}
            current = current.tb_next
        return selected if current is None else unavailable
    except Exception:
        return unavailable


class CacheRetirement:
    def __init__(self, case, home, project, public, added, source, read_document, snapshotter, before_native, residual_scanner):
        self.fds = []
        self.windows = None
        self.darwin_metadata = None
        try:
            self.darwin_metadata = _DARWIN['RetirementMetadata']() if _DARWIN is not None else None
            self.metadata_check = self.darwin_metadata.check if self.darwin_metadata is not None else metadata
            self.case, self.profile, self.project = case, home / '.claude', project
            self.read_document, self.snapshotter, self.before_native = read_document, snapshotter, before_native
            require(callable(residual_scanner))
            self.residual_scanner = residual_scanner
            state = read_document(project / '.uap/state-v2.json')
            require(type(state.get('schema_version')) is int and state['schema_version'] == 5)
            records = [row for row in state['installations'] if row['installation_id'] == public['installation_id']]
            require(len(records) == 1)
            record = records[0]
            require(record['declared_name'] == record['package']['declared_name'] == public['name']
                    and record['source']['repository'] == source['repo']
                    and record['source']['package_subpath'] == 'skills/' + source['folder']
                    and record['source']['repository'].strip('/') + '/'
                        + record['source']['package_subpath'].strip('/') == public['source'])
            public_clients = [v for v in public['clients'] if v['client_id'] == 'claude' and v['scope'] == 'project']
            bindings = [v for v in record['clients'].values() if v['client_id'] == 'claude' and v['scope'] == 'project']
            require(len(public_clients) == len(public['clients']) == len(bindings) == len(record['clients']) == 1)
            binding = bindings[0]
            self.installation_id, self.binding_id = record['installation_id'], binding['client_binding_id']
            require(record['clients'].get(binding['client_binding_id']) == binding)
            for key, expected in {'materialization': 'materialized', 'activation': 'active',
                    'verification': 'installation_verified', 'authentication': 'not_required', 'policy': 'allowed'}.items():
                require(binding[key] == public_clients[0][key] == expected)
            revision = public_clients[0]['package_revision']
            require(record['source']['resolved_revision'] == revision['resolved_revision']
                    and record['source']['tree_digest'] == revision['tree_digest']
                    and record['package']['manifest_digest'] == revision['manifest_digest'])
            rows = added['items']
            require(len(rows) == 1 and rows[0]['targetId'] == 'claude')
            self.active = Path(rows[0]['destinationPath'])
            require(self.active == project / '.claude/skills' / binding['physical_artifact_id']
                    and binding['target_locator'] == str(self.active))
            objects = [v for v in binding['native_objects'] if v['kind'] == 'claude_project_plugin_cache']
            require(len(objects) == 1)
            receipt = objects[0]
            parts = Path(receipt['source_relative']).parts
            require(len(parts) == 5 and parts[:2] == ('plugins', 'cache')
                    and re.fullmatch(r'agentplugins-[0-9a-f]{12}', parts[2])
                    and parts[3] == record['declared_name'] and parts[4] not in ('.', '..')
                    and receipt['source_relative'] == '/'.join(parts)
                    and parts[4] == (record['package'].get('version') or '0.0.0'))
            self.market, self.name = parts[2], parts[3]
            self.key = self.name + '@' + self.market
            require(receipt['logical_name'] == self.name
                    and receipt['object_id'] == 'claude-project-cache:' + self.key
                    and receipt['path'] == str(self.active / '.agentplugins-plugin')
                    and receipt['protection_class'] == 'managed' and not receipt.get('user_modified', False)
                    and re.fullmatch(r'sha256:[0-9a-f]{64}', receipt['managed_digest']))
            self.receipt = {k: receipt[k] for k in ('object_id', 'source_relative', 'managed_digest')}
            self.cache = self.profile.joinpath(*parts)
            require('metadata:0:' + '/'.join(parts) not in before_native)
            self.parent = self.cache.parent
            if _WINDOWS is not None:
                self.windows = _WINDOWS['Backend'](
                    case, self.profile, self.parent, self.cache, self.active / '.agentplugins-plugin')
                self.before = self.windows.before
                self.file_count, self.byte_count = self.windows.file_count, self.windows.byte_count
            else:
                self.anchors = {}
                for path in (self.profile, *list(self.parent.parents)[:3], self.parent):
                    require(path == self.profile or path.is_relative_to(self.profile))
                    info = ordinary(path)
                    self.anchors[path] = (info.st_mode, info.st_dev, info.st_ino, info.st_uid, info.st_gid)
                self.parent_fd = open_directory(self.parent, metadata_checker=self.metadata_check); self.fds.append(self.parent_fd)
                self.cache_fd = open_directory(self.cache, metadata_checker=self.metadata_check); self.fds.append(self.cache_fd)
                self.before_siblings = entries(self.parent_fd)
                self.before, self.file_count, self.byte_count = tree(self.cache_fd, metadata_checker=self.metadata_check)
                require(self.file_count > 0)
                require('.orphaned_at' not in self.before)
                bundle_fd = open_directory(self.active / '.agentplugins-plugin', metadata_checker=self.metadata_check)
                try:
                    bundle, _, _ = tree(bundle_fd, metadata_checker=self.metadata_check)
                    require(content(bundle) == content(self.before))
                finally:
                    os.close(bundle_fd)
            self.installed = read_document(self.profile / 'plugins/installed_plugins.json')
            self.markets = read_document(self.profile / 'plugins/known_marketplaces.json')
            require(type(self.installed.get('version')) is int and self.installed['version'] == 2)
            selected = {k: v for k, v in self.installed['plugins'].items() if k.endswith('@' + self.market)}
            require(set(selected) == {self.key} and len(selected[self.key]) == 1)
            row = selected[self.key][0]
            require(row['scope'] == 'project' and row['projectPath'] == str(project)
                    and row['installPath'] == str(self.cache))
            registered = self.markets[self.market]
            require(registered['source'] == {'source': 'directory', 'path': str(self.active)}
                    and registered['installLocation'] == str(self.active))
            self.guard()
        except BaseException:
            self.close()
            raise

    def close(self):
        if self.windows is not None:
            self.windows.close()
        while self.fds:
            os.close(self.fds.pop())
        if self.darwin_metadata is not None:
            self.darwin_metadata.close()

    def guard(self):
        if self.windows is not None:
            self.windows.guard()
            return
        for path, original in self.anchors.items():
            info = ordinary(path)
            require((info.st_mode, info.st_dev, info.st_ino, info.st_uid, info.st_gid) == original)
        named_directory(self.parent, self.parent_fd, metadata_checker=self.metadata_check)

    def finish(self, residuals, cleanup):
        try:
            require(cleanup['schema_version'] == 1 and cleanup['result'] == 'success'
                    and cleanup['outcome'] == 'completed' and cleanup['scope'] == 'project')
            actions = cleanup['actions']
            require(len(actions) == 1 and actions[0]['installation_id'] == self.installation_id
                    and actions[0]['binding_id'] == self.binding_id and actions[0]['client_id'] == 'claude'
                    and actions[0]['action'] == 'remove')
            self.guard()
            if self.windows is not None:
                quarantine, moved, after, marker = self.windows.retired()
            else:
                require(not self.cache.exists() and not self.cache.is_symlink())
                after_siblings = entries(self.parent_fd)
                retained = set(after_siblings) - set(self.before_siblings)
                require(len(retained) == 1)
                nonce = retained.pop()
                require(re.fullmatch(r'\.agentplugins-cache-retire-[0-9a-f]{32}', nonce))
                require({k: v for k, v in self.before_siblings.items() if k != self.cache.name}
                        == {k: v for k, v in after_siblings.items() if k != nonce})
                quarantine = self.parent / nonce
                quarantine_fd = open_directory(quarantine, metadata_checker=self.metadata_check); self.fds.append(quarantine_fd)
                info = os.fstat(quarantine_fd)
                require(stat.S_IMODE(info.st_mode) == 0o700 and info.st_uid == os.geteuid()
                        and set(entries(quarantine_fd)) == {'retired'})
                moved = quarantine / 'retired'
                named_directory(moved, self.cache_fd, metadata_checker=self.metadata_check)
                after, _, _ = tree(self.cache_fd, metadata_checker=self.metadata_check)
                marker = after.pop('.orphaned_at', None)
                if marker is not None:
                    require(marker[0] == 'file' and marker[5] == 13)
                    fd = os.open('.orphaned_at', os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK,
                                 dir_fd=self.cache_fd)
                    try:
                        held = os.fstat(fd)
                        self.metadata_check(fd)
                        require(stat.S_ISREG(held.st_mode) and held.st_nlink == 1
                                and (held.st_dev, held.st_ino, held.st_size) == (marker[2], marker[3], 13))
                        body = os.read(fd, 14)
                        self.metadata_check(fd)
                        require(_FILES['identity'](held) == _FILES['identity'](os.fstat(fd))
                                == _FILES['identity'](os.stat('.orphaned_at', dir_fd=self.cache_fd, follow_symlinks=False)))
                        require(re.fullmatch(rb'[1-9][0-9]{12}', body)
                                and hashlib.sha256(body).hexdigest() == marker[-1])
                    finally:
                        os.close(fd)
                require(after == self.before)
            installed = self.read_document(self.profile / 'plugins/installed_plugins.json')
            markets = self.read_document(self.profile / 'plugins/known_marketplaces.json')
            require(same_json(installed, dict(self.installed, plugins={k: v for k, v in self.installed['plugins'].items()
                    if k != self.key})) and same_json(markets, {k: v for k, v in self.markets.items() if k != self.market}))
            current = self.snapshotter((self.profile,))
            require(all(current.get(path) == value for path, value in self.before_native.items()))
            if self.windows is not None:
                # Match snapshot's original Windows keys; never normalize raw evidence.
                exact_files = {'.claude/' + str(moved.relative_to(self.profile) / Path(path))
                               for path, row in after.items() if row[0] == 'file'}
            else:
                prefix = '.claude/' + moved.relative_to(self.profile).as_posix() + '/'
                exact_files = {prefix + path for path, row in after.items() if row[0] == 'file'}
            require(residuals and all(path in exact_files for path in residuals))
            fresh_residuals = self.residual_scanner(current)
            require(fresh_residuals and all(path in exact_files for path in fresh_residuals))
            # Recheck the complete retained tree after native-registry/foreign reads.
            if self.windows is not None:
                self.windows.recheck(quarantine, moved, marker)
            else:
                stable, _, _ = tree(self.cache_fd, metadata_checker=self.metadata_check)
                if marker is not None:
                    require(stable.pop('.orphaned_at', None) == marker)
                require(stable == self.before)
                self.guard(); named_directory(quarantine, quarantine_fd, metadata_checker=self.metadata_check); named_directory(moved, self.cache_fd, metadata_checker=self.metadata_check)
                final = os.fstat(quarantine_fd)
                require((final.st_mode, final.st_uid) == (info.st_mode, info.st_uid))
                require(not self.cache.exists() and not self.cache.is_symlink())
            return {'status': 'verified-cache-retirement-at-checkpoint',
                    'original': self.cache.relative_to(self.case).as_posix(),
                    'retired': moved.relative_to(self.case).as_posix(), 'receipt': self.receipt,
                    'file_count': self.file_count, 'bytes': self.byte_count,
                    'snapshot_equality_sha256': hashlib.sha256(json.dumps(self.before, sort_keys=True).encode()).hexdigest(),
                    **(self.windows.proof() if self.windows is not None else {
                        'cache_device': os.fstat(self.cache_fd).st_dev,
                        'cache_inode': os.fstat(self.cache_fd).st_ino}),
                    **({'darwin_metadata': self.darwin_metadata.evidence()}
                       if self.darwin_metadata is not None else {}),
                    'orphaned_marker_present': marker is not None, 'writer_closure_claimed': False,
                    'matched_residual_count': len(residuals)}
        except (OSError, ValueError, TypeError, KeyError) as error:
            return {'status': 'unresolved-cache-retirement',
                    'diagnostic': retirement_diagnostic(error)}
        finally:
            self.close()
