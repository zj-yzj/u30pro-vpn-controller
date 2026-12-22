import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp, mkdir, readFile, writeFile, rm, copyFile} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import path from 'node:path';
import {createManifest, licenseNames, packageModule, renderPinned, renderSupervisor, sha256, zipFiles} from './package.mjs';

test('Supervisor pins require exactly one placeholder and exact lowercase digests',()=>{
  const pins=['a'.repeat(64),'b'.repeat(64),'c'.repeat(64)];
  const markers=['@@MIHOMO_SHA256@@','@@CONFIG_RULE_SHA256@@','@@CONFIG_GLOBAL_SHA256@@'];
  const template=markers.join('/');
  assert.equal(renderPinned(template,...pins),pins.join('/'));
  for(const marker of markers){
    assert.throws(()=>renderPinned(template.replace(marker,''),...pins),/placeholder/);
    assert.throws(()=>renderPinned(template+marker,...pins),/placeholder/);
  }
  assert.throws(()=>renderPinned(template+'@@UNEXPECTED_SHA256@@',...pins),/Unrendered/);
  assert.throws(()=>renderPinned(template,...pins.slice(0,2),'A'.repeat(64)),/digest/);
});
test('Actual dual-mode template and reviewed rule sets are packaged together',async t=>{
  const tmp=await mkdtemp(path.join(tmpdir(),'u30pro-dual-mode-'));
  t.after(()=>rm(tmp,{recursive:true,force:true}));
  const root=path.join(tmp,'module'), payload=path.join(root,'payload'), zip=path.join(tmp,'module.zip');
  await mkdir(path.join(payload,'rules'),{recursive:true});
  const device=new URL('../web-manager/device/',import.meta.url);
  const rules=['cn-domain.mrs','cn-ip.mrs','private-domain.mrs'];
  const pins=JSON.parse(await readFile(new URL('./rules.json',import.meta.url),'utf8'));
  assert.deepEqual(Object.keys(pins).sort(),rules);
  for(const name of ['config-rule.yaml','config-global.yaml',...rules.map(rule=>'rules/'+rule)])
    await copyFile(new URL(name,device),path.join(payload,name));
  const core='f'.repeat(64), supervisor=await renderSupervisor(payload,core);
  assert.ok(supervisor.includes(core));
  assert.doesNotMatch(supervisor,/@@[A-Z0-9_]+@@/);
  for(const cfg of ['config-rule.yaml','config-global.yaml'])
    assert.ok(supervisor.includes(sha256(await readFile(path.join(payload,cfg)))));
  const config=await readFile(path.join(payload,'config-rule.yaml'),'utf8');
  for(const name of rules) assert.ok(config.includes('/cache/rules/'+name));
  for(const name of ['module.prop','customize.sh','service.sh','action.sh','uninstall.sh','u30setup',
    'payload/webctl','payload/webbridge','payload/U30ProVPN.apk','payload/U30ProVPN.txt','payload/control.sh'])
    await writeFile(path.join(root,name),'fixture');
  for(const name of licenseNames){
    const dest=path.join(root,'licenses',name);
    await mkdir(path.dirname(dest),{recursive:true});
    await writeFile(dest,'fixture');
  }
  await writeFile(path.join(payload,'vpn-service.sh'),supervisor);
  await packageModule(root,zip);
  const manifest=JSON.parse(await readFile(path.join(root,'manifest.json'),'utf8'));
  for(const name of rules){
    const record=manifest.files.find(f=>f.path==='payload/rules/'+name);
    assert.equal(record.sha256,pins[name]);
    assert.equal(record.mode,0o600);
  }
  const rule=path.join(payload,'rules','cn-ip.mrs');
  await writeFile(rule,'wrong rule');
  await assert.rejects(packageModule(root,zip),/Rule digest mismatch/);
  await rm(rule);
  await assert.rejects(packageModule(root,zip),/Required payload missing/);
  for (const relative of ['config.yaml','system-tune.sh','rules/unreviewed.mrs']){
    const file=path.join(payload,relative);
    await writeFile(file,'unreviewed');
    await assert.rejects(createManifest(root),/Unreviewed module file/);
    await rm(file);
  }
  await writeFile(path.join(root,'licenses','unlisted.txt'),'unreviewed');
  await assert.rejects(createManifest(root),/Unreviewed module file/);
});
test('Manifest records exact bytes, POSIX modes and sorted relative paths without itself',async t=>{
  const root=await mkdtemp(path.join(tmpdir(),'u30pro-package-test-'));
  t.after(()=>rm(root,{recursive:true,force:true}));
  await mkdir(path.join(root,'payload'));
  await writeFile(path.join(root,'payload/webctl'),'abc');
  await writeFile(path.join(root,'module.prop'),'id=codex_u30pro_vpn\n');
  const manifest=await createManifest(root);
  assert.equal(manifest.schema,1);
  assert.deepEqual(manifest.files.map(x=>x.path),['module.prop','payload/webctl']);
  assert.equal(manifest.files[1].sha256,'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad');
  assert.equal(manifest.files[1].bytes,3);
  assert.equal(manifest.files[1].mode,0o700);
  assert.equal(manifest.files[0].mode,0o600);
  await writeFile(path.join(root,'manifest.json'),'{}');
  assert.equal((await createManifest(root)).files.length,2);
});
test('Unreviewed files and third-party core bytes cannot enter module manifest',async t=>{
  const root=await mkdtemp(path.join(tmpdir(),'u30pro-package-test-'));
  t.after(()=>rm(root,{recursive:true,force:true}));
  await writeFile(path.join(root,'mihomo'),'secret');
  await assert.rejects(createManifest(root),/Unreviewed/);
});
test('ZIP output is deterministic, contains POSIX execute modes and no traversal',()=>{
  const files=[{path:'u30setup',data:Buffer.from('elf'),mode:0o700}];
  const zip=zipFiles(files);
  assert.deepEqual(zip,zipFiles(files));
  assert.equal(zip.readUInt32LE(0),0x04034b50);
  const central=zip.indexOf(Buffer.from([0x50,0x4b,0x01,0x02]));
  assert.equal(zip.readUInt16LE(central+4)>>8,3);
  assert.equal(zip.readUInt32LE(central+38)>>>16,0o100700);
  assert.throws(()=>zipFiles([{path:'../oops',data:Buffer.alloc(0),mode:0o600}]),/Unsafe/);
  assert.throws(()=>zipFiles([...files,...files]),/Duplicate/);
});
