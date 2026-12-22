import {badge,formatBadge,renderPanel,version as uiVersion} from '../web-manager/ui/version.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {version} from './package.mjs';

const root=new URL('../',import.meta.url);
const source=relative=>readFile(new URL(relative,root),'utf8');
function attribute(xml,key){
  const value=new RegExp('android:'+key+'="([^"]+)"').exec(xml);
  assert.ok(value,'Missing Android '+key);return value[1];
}
test('Release versions agree across package, backend and Android entry points',async()=>{
  assert.equal(version,'2.2.0-rc.2');
  for(const file of ['package.json','package-lock.json']){
    const data=JSON.parse(await source(file));assert.equal(data.version,version,file);
    if(data.packages)assert.equal(data.packages[''].version,version,file+' root package');
  }
  for(const file of ['web-manager/internal/manager/types.go','web-manager/internal/installer/manifest.go','web-manager/internal/nativebridge/protocol.go'])
    assert.equal(/^\s*(?:const )?Version\s*=\s*"([^"]+)"/m.exec(await source(file))?.[1],version,file);
  for(const file of ['native-manager/android/AndroidManifest.xml','installer-app/android/AndroidManifest.xml'])
    assert.equal(attribute(await source(file),'versionName'),version,file);
  for(const file of ['release/build.ps1','installer-app/build.ps1','release/verify.ps1'])
    assert.ok((await source(file)).includes("'"+version+"'"),file+' release gate');
});
test('Release candidate advances Android and module versions together',async()=>{
  const native=Number(attribute(await source('native-manager/android/AndroidManifest.xml'),'versionCode'));
  const installer=Number(attribute(await source('installer-app/android/AndroidManifest.xml'),'versionCode'));
  const props=await source('release/module/module.prop.in');
  assert.equal(native,14,'RC2 control application version code');
  assert.equal(installer,220002);
  assert.equal(Number(/^versionCode=(\d+)$/m.exec(props)?.[1]),installer,'Magisk and installer release codes');
  assert.match(props,/^version=@@VERSION@@$/m);
});
test('Web badge matches the release and cannot drift into a hardcoded label',async()=>{
  assert.equal(uiVersion,version);
  assert.equal(badge,'v2.2 RC2');
  const template=await source('web-manager/ui/panel.js');
  const panel=renderPanel(template);
  assert.deepEqual([...panel.matchAll(/<span class="ver-badge">([^<]*)<\/span>/g)].map(m=>m[1]),[badge]);
  assert.throws(()=>renderPanel(panel));
  assert.throws(()=>renderPanel(template+template));
  assert.equal(formatBadge('3.5.0'),'v3.5');
  assert.equal(formatBadge('3.5.1-rc.12'),'v3.5.1 RC12');
  assert.throws(()=>formatBadge('3.5.1-rc.2<'));
});
