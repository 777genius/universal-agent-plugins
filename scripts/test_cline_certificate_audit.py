"""Bounded Cline CA bootstrap custody; no vendor process or model execution."""
import hashlib
import io
import json
import os
from pathlib import Path
from runpy import run_path
import shutil
import ssl
import tempfile
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
SUBJECT = run_path(str(ROOT / 'scripts/cline_certificate_audit.py'))
CERT = ssl.DER_cert_to_PEM_cert(ssl.create_default_context().get_ca_certs(binary_form=True)[0]).encode()
BUNDLE = CERT * ((1 << 20) // len(CERT) + 1)


def create_symlink(link, target):
    try:
        link.symlink_to(target)
    except OSError as error:
        if os.name == 'nt' and getattr(error, 'winerror', None) == 1314:
            raise unittest.SkipTest('Windows runner lacks symlink privilege (1314)') from error
        raise


class ClineCertificateCustodyTests(unittest.TestCase):
    def fixture(self, root, mutation=None, body=BUNDLE):
        case = root / 'case'; home = case / 'home'; project = case / 'project'
        for directory in (home / '.cline', project):
            directory.mkdir(parents=True)
        foreign = home / '.cline/foreign-neighbor.txt'; foreign.write_bytes(b'foreign original\n')
        ca = home / '.cline/cli-node-extra-ca-certs.pem'
        def probe():
            ca.write_bytes(body)
            if mutation: mutation(ca, foreign)
            return {'exit_code': 0, 'timeout': False, 'stdout_full': '3.0.74\n'}
        return case, home, foreign, ca, probe

    def test_large_certificate_is_fully_bound_and_raw_residual_retained(self):
        with tempfile.TemporaryDirectory() as directory:
            case, home, foreign, ca, probe = self.fixture(Path(directory).resolve())
            subject = SUBJECT['ClineCertificateAudit'](case, home, (foreign,), probe)
            residuals = [SUBJECT['RESIDUAL']]
            self.assertTrue(subject.finish(residuals))
            self.assertEqual(residuals, [SUBJECT['RESIDUAL']])
            self.assertGreater(subject.evidence['bytes'], 1 << 20)
            self.assertEqual(subject.evidence['sha256'], hashlib.sha256(BUNDLE).hexdigest())
            self.assertNotIn('-----BEGIN', str(subject.evidence))
            for other in ([], residuals + ['.cline/owned-test.json'], ['.cline/other.pem: unscanned-too-large']):
                self.assertFalse(subject.finish(other))

    def test_type_size_format_and_foreign_changes_refuse_capture(self):
        mutations = ('invalid', 'cap', 'hardlink', 'symlink', 'foreign')
        for mutation in mutations:
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as directory:
                def mutate(ca, foreign):
                    if mutation == 'hardlink': os.link(ca, ca.with_name('alias'))
                    elif mutation == 'symlink':
                        ca.rename(ca.with_name('actual')); create_symlink(ca, 'actual')
                    elif mutation == 'foreign': foreign.write_bytes(b'changed')
                body = b'not a certificate' if mutation == 'invalid' else BUNDLE
                case, home, foreign, ca, probe = self.fixture(Path(directory).resolve(), mutate, body)
                changes = {'MAX_BYTES': len(body)-1} if mutation == 'cap' else {}
                with patch.dict(SUBJECT['ClineCertificateAudit'].__init__.__globals__, changes), self.assertRaises((ValueError, OSError)):
                    SUBJECT['ClineCertificateAudit'](case, home, (foreign,), probe)

    def test_existing_file_and_failed_or_wrong_version_probe_never_bind(self):
        for mutation in ('existing', 'failed', 'wrong', 'timeout'):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as directory:
                case, home, foreign, ca, probe = self.fixture(Path(directory).resolve())
                if mutation == 'existing': ca.write_bytes(BUNDLE)
                def invoke():
                    result=probe()
                    if mutation=='failed': result['exit_code']=1
                    elif mutation=='wrong': result['stdout_full']='3.0.75'
                    elif mutation=='timeout': result['timeout']=True
                    return result
                with self.assertRaises(ValueError): SUBJECT['ClineCertificateAudit'](case, home, (foreign,), invoke)

    def test_late_file_and_ancestor_mutations_refuse(self):
        for mutation in ('content', 'replace', 'delete', 'hardlink', 'symlink', 'parent', 'foreign'):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as directory:
                case, home, foreign, ca, probe = self.fixture(Path(directory).resolve())
                subject = SUBJECT['ClineCertificateAudit'](case, home, (foreign,), probe)
                if mutation == 'content':
                    times=ca.stat(); body=bytearray(ca.read_bytes());body[len(body)//2]^=1;ca.write_bytes(body)
                    os.utime(ca, ns=(times.st_atime_ns,times.st_mtime_ns))
                elif mutation == 'replace':
                    replacement=ca.with_name('new');replacement.write_bytes(BUNDLE);replacement.replace(ca)
                elif mutation == 'delete': ca.unlink()
                elif mutation == 'hardlink': os.link(ca, ca.with_name('alias'))
                elif mutation == 'symlink':
                    ca.rename(ca.with_name('actual'));create_symlink(ca, 'actual')
                elif mutation == 'parent':
                    moved=home / 'saved';ca.parent.rename(moved);shutil.copytree(moved, ca.parent)
                elif mutation == 'foreign': foreign.write_bytes(b'changed')
                with self.assertRaises((ValueError, OSError)): subject.guard()

    def test_content_comparison_refuses_even_when_identity_projection_is_equal(self):
        # Independently force the metadata comparison to be uninformative.
        # Full content hashing must still reject an equal-length in-place write.
        with tempfile.TemporaryDirectory() as directory:
            case, home, foreign, ca, probe = self.fixture(Path(directory).resolve())
            files=SUBJECT['ClineCertificateAudit'].__init__.__globals__['_FILES']
            with patch.dict(files, {'identity': lambda info: ('fixed-metadata',)}):
                subject=SUBJECT['ClineCertificateAudit'](case, home, (foreign,), probe)
                body=bytearray(ca.read_bytes());body[len(body)//2]^=1;ca.write_bytes(body)
                with self.assertRaises(ValueError): subject.guard()

    def test_invalid_pem_payload_and_certificate_count_refuse(self):
        for body in (b'-----BEGIN CERTIFICATE-----\nYQ==\n-----END CERTIFICATE-----\n', CERT+b'payload', b'payload'+CERT):
            with tempfile.TemporaryDirectory() as directory:
                case,home,foreign,ca,probe=self.fixture(Path(directory).resolve(), body=body)
                with self.assertRaises((ValueError, ssl.SSLError)):SUBJECT['ClineCertificateAudit'](case,home,(foreign,),probe)
        with tempfile.TemporaryDirectory() as directory:
            case,home,foreign,ca,probe=self.fixture(Path(directory).resolve(), body=CERT*2)
            with patch.dict(SUBJECT['ClineCertificateAudit'].__init__.__globals__, {'MAX_CERTIFICATES':1}), self.assertRaises(ValueError):
                SUBJECT['ClineCertificateAudit'](case,home,(foreign,),probe)


class ClineCertificateCompositionTests(unittest.TestCase):
    def test_main_passes_real_version_evidence_to_selected_cline_skill_case(self):
        from live_install_audit_env_support import load_audit
        audit=load_audit()
        with tempfile.TemporaryDirectory() as directory:
            root=Path(directory).resolve(); scratch=root/'scratch'; scratch.mkdir()
            cli=root/'inert-uap'; cli.write_text('never executed')
            native=str(root/'inert-cline'); reports=root/'reports'; output=io.StringIO()
            expected={'status':'reported','value':'3.0.74','exit_code':0}
            def version_command(argv, env, cwd, timeout=105, **kwargs):
                self.assertTrue(Path(env['HOME']).is_relative_to(scratch))
                self.assertTrue(Path(cwd).is_relative_to(scratch))
                self.assertEqual(argv, [native,'--version'] if argv[0]==native else [str(cli),'version'])
                return {'exit_code':0,'timeout':False,'stdout_tail':'3.0.74\n' if argv[0]==native else 'agentplugins 0.1.115\n','stderr_tail':''}
            argv=['live-install-audit.py','--cli',str(cli),'--target','cline','--kind','skill','--limit','1','--report-dir',str(reports)]
            with (patch.object(audit.sys,'argv',argv), patch.object(audit.sys,'stdout',output),
                  patch.dict(audit.os.environ,{'AUDIT_VENDOR_OUTCOME':'success'}),
                  patch.dict(audit.AGENT_BINARIES,{'cline':native},clear=True),
                  patch.object(audit,'published_audit_temp_parent',return_value=scratch),
                  patch.object(audit,'call',side_effect=version_command) as command,
                  patch.object(audit,'do_case',return_value={'status':'incomplete-native-proof'}) as case):
                # This checks routing/version plumbing only; it cannot qualify
                # native lifecycle proof from a mocked case result.
                self.assertEqual(audit.main(),1)
            self.assertEqual(command.call_count,2)
            case.assert_called_once()
            self.assertEqual(case.call_args.args[1:3],('cline','skill'))
            self.assertEqual(case.call_args.args[3],json.loads(audit.FIXTURES.read_text())['skills'][0])
            self.assertEqual(case.call_args.kwargs.get('client_version'),expected)
            report=json.loads((reports/'cline-skill.json').read_text())
            self.assertEqual(report['client_version'],expected)
            self.assertEqual(report['passed'],0)

    def test_real_case_gate_retains_raw_ca_and_every_old_removal_condition(self):
        from live_install_audit_env_support import load_audit
        for mutation in (None, 'old-counterfactual', 'post-list', 'registration', 'skill-leftover', 'lock', 'extra-residual'):
            with self.subTest(mutation=mutation), tempfile.TemporaryDirectory() as directory:
                root=Path(directory).resolve(); audit=load_audit(); operations=[]
                native=str(root/'inert-cline'); cli=str(root/'inert-uap')
                public={'installation_id':'owned-id','name':'skill-owned-test','source':'example/skills/skills/owned-test',
                        'clients':[{'client_id':'cline','scope':'project','materialization':'materialized',
                                    'activation':'active','authentication':'not_required','policy':'allowed',
                                    'verification':'installation_verified'}]}
                def perform(argv, env, cwd, timeout=105, **kwargs):
                    cwd=Path(cwd);home=cwd.parent/'home';ca=home/'.cline/cli-node-extra-ca-certs.pem'
                    if argv[0]==native:
                        self.assertEqual(argv[1:], ['--version']);self.assertEqual(operations,[])
                        self.assertTrue(kwargs.get('capture_full'));ca.write_bytes(BUNDLE)
                        return {'exit_code':0,'timeout':False,'stdout_full':'3.0.74\n','stdout_tail':'3.0.74\n','stderr_tail':''}
                    self.assertEqual(argv[0],cli)
                    op=argv[2] if argv[1]=='skills' else argv[1];operations.append(op)
                    active=cwd/'.cline/skills/owned-test/SKILL.md'
                    if op=='add':
                        if not ca.exists():ca.write_bytes(BUNDLE)
                        active.parent.mkdir(parents=True,exist_ok=True);active.write_text('---\nname: owned-test\ndescription: inert test\n---\n')
                        (cwd/'uap.toml').write_text('owned-test');(cwd/'uap.lock').write_text('owned-test')
                    elif op=='remove':
                        if mutation!='skill-leftover':active.unlink();active.parent.rmdir()
                        if mutation!='lock':(cwd/'uap.lock').unlink()
                        if mutation=='extra-residual':(home/'.cline/owned-test.json').write_text('owned-test')
                    removed='remove' in operations
                    document=({'schema_version':1,'command':'skills add','result':'success','status':'succeeded',
                               'readiness':'ready','scope':'project'} if op=='add' else
                              {'data':{'installations':([public] if not removed or mutation=='registration' else [])}})
                    return {'exit_code':1 if mutation=='post-list' and removed and op=='list' else 0,
                            'stdout_tail':'','stderr_tail':'','timeout':False,'_json':document}
                item={'name':'owned-test','repo':'example/skills','folder':'owned-test','source':'unused',
                      'skill_md_git_blob_sha1':'0'*40}
                with (patch.object(audit.sys,'platform','win32'),
                      patch.dict(audit.AGENT_BINARIES,{'cline':native},clear=True),
                      patch.object(audit,'call',side_effect=perform),
                      patch.object(audit,'matching_installations',return_value=[public]),
                      patch.object(audit,'matches_pinned_skill_bytes',return_value=True),
                      patch.object(audit,'locked_skill_is_pinned',side_effect=lambda project,*a:(project/'uap.lock').exists())):
                    version=None if mutation=='old-counterfactual' else {'status':'reported','value':'3.0.74','exit_code':0}
                    row=audit.do_case(cli,'cline','skill',item,0,root,{},client_version=version)
                self.assertEqual(operations,['add','list','add','list','remove','list'], {k:row.get(k) for k in ['status','skill_path','lock_written','lock_contains_identity','lock_exact_source_pinned','skill_bytes_match','listed_identity','prepared_binding','native_file_delta','native_residuals']})
                self.assertIn(SUBJECT['RESIDUAL'],row['native_residuals'])
                self.assertEqual(row['status'],'passed' if mutation is None else 'cleanup-failed',row)
                self.assertEqual(row['removal_verified'],mutation is None)
                self.assertTrue(row['repeat_verified'])
                self.assertTrue(row['sentinels_preserved'])
                if mutation=='old-counterfactual':self.assertNotIn('cline_certificate_retention',row)
                else:self.assertEqual(row['cline_certificate_retention']['sha256'],hashlib.sha256(BUNDLE).hexdigest())


if __name__ == '__main__':
    unittest.main()
