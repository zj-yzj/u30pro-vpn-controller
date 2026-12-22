import {version} from './version.mjs';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
import vm from 'node:vm';
import * as crypto from 'node:crypto';
import {loadPinnedForge} from './forge-package.mjs';
const dir=path.dirname(fileURLToPath(import.meta.url));
const context={module:{exports:{}},Uint8Array,ArrayBuffer,setTimeout,clearTimeout,setImmediate,console,crypto:crypto.webcrypto};context.exports=context.module.exports;context.window=context;context.self=context;
vm.createContext(context);
vm.runInContext((await loadPinnedForge()).source,context);
const forge=context.module.exports;
vm.runInContext(await readFile(path.join(dir,'logic.js'),'utf8'),context);
const logic=context.createVPNLogic(forge,n=>new Uint8Array(crypto.randomBytes(n)));
const keys=crypto.generateKeyPairSync('rsa',{modulusLength:2048,publicKeyEncoding:{type:'spki',format:'pem'},privateKeyEncoding:{type:'pkcs8',format:'pem'}});
const LABEL=Buffer.from('u30pro-vpn-web-v1');
function decrypt(envelope){const e=JSON.parse(Buffer.from(envelope,'base64url'));const key=crypto.privateDecrypt({key:keys.privateKey,padding:crypto.constants.RSA_PKCS1_OAEP_PADDING,oaepHash:'sha256',oaepLabel:LABEL},Buffer.from(e.key,'base64'));const data=Buffer.from(e.data,'base64');const d=crypto.createDecipheriv('aes-256-gcm',key,Buffer.from(e.iv,'base64'));d.setAAD(LABEL);d.setAuthTag(data.subarray(-16));return JSON.parse(Buffer.concat([d.update(data.subarray(0,-16)),d.final()]).toString('utf8'));}
let passed=0;
function test(name,fn){fn();passed++;console.log('PASS '+name);}
test('RSA OAEP SHA256 and AES GCM interoperability with independent Node crypto',()=>{const sealed=logic.envelope(keys.publicKey,'update-subscription',{url:'https://private.example/订阅?token=never-print'},1700000000123);const r=decrypt(sealed);assert.equal(r.url,'https://private.example/订阅?token=never-print');assert.equal(r.issuedAt,1700000000123);assert.equal(r.action,'update-subscription');assert.equal(r.v,1);assert.equal(Buffer.from(r.nonce,'base64url').length,16);assert.match(sealed,/^[A-Za-z0-9_-]+$/);});
test('Each envelope has independent random IV/key and nonce',()=>{const a=logic.envelope(keys.publicKey,'set-enabled',{enabled:false},1),b=logic.envelope(keys.publicKey,'set-enabled',{enabled:false},1);assert.notEqual(a,b);assert.notEqual(decrypt(a).nonce,decrypt(b).nonce);});
test('Input validation rejects shell-shaped node IDs and non HTTPS URLs',()=>{assert.throws(()=>logic.envelope(keys.publicKey,'select',{id:"n-'; touch /oops"},1),/INVALID_INPUT/);assert.throws(()=>logic.envelope(keys.publicKey,'update-subscription',{url:'file:///data/secret'},1),/INVALID_INPUT/);assert.throws(()=>logic.validateAction('root',{command:'id'}),/INVALID_INPUT/);});
test('Bridge errors never surface raw logs or private response details',()=>{assert.throws(()=>logic.unwrap({success:false,content:'https://secret.example/token'}),/BRIDGE_ERROR/);assert.equal(logic.safeMessage('https://secret.example/token').includes('secret'),false);assert.throws(()=>logic.unwrap({success:true,content:'{"ok":false,"error":{"code":"BUSY","message":"private raw error"}}'}),/BUSY/);});
test('Lowercase backend error codes distinguish failed control and incomplete rollback',()=>{assert.match(logic.safeMessage('busy'),/上一项操作/);assert.match(logic.safeMessage('control_failed'),/目标状态可能已保存/);assert.match(logic.safeMessage('rollback_failed'),/恢复尚未完成/);assert.doesNotMatch(logic.safeMessage('storage_failed'),/保留|恢复原配置/);assert.equal(logic.safeMessage('unexpected'),'操作未完成，请查看提示并刷新状态。');});
test('Unconfigured enable errors direct users to add a subscription in direct and asynchronous replies',()=>{assert.match(logic.safeMessage('not_configured'),/订阅/);assert.match(logic.safeMessage('not_configured'),/VPN/);assert.match(logic.jobFailureMessage({message:'请先添加有效订阅，再开启 VPN'}),/订阅/);assert.match(logic.jobFailureMessage({code:'not_configured',message:'ignored'}),/订阅/);});
test('Job failure messages allow only known safe semantics and do not promise universal rollback',()=>{assert.match(logic.jobFailureMessage({message:'订阅下载失败，已保留原配置'}),/已保留原配置/);assert.match(logic.jobFailureMessage({message:'恢复未完成，请查看运行状态后重试'}),/恢复尚未完成/);assert.doesNotMatch(logic.jobFailureMessage({message:'节点应用失败，已恢复原配置'}),/已恢复|已保留/);assert.equal(logic.jobFailureMessage({message:'https://secret.example/token'}),'操作未完成，请查看提示并刷新状态。');assert.match(logic.jobFailureMessage({code:'control_failed',message:'ignored'}),/目标状态可能已保存/);});
test('Status filters malformed node IDs without interpreting node display markup',()=>{const r=logic.cleanStatus({ok:true,running:true,desiredEnabled:true,state:'running',nodes:[{id:'n-12345678',name:'<img src=x onerror=alert(1)>',type:'vless'},{id:'../../secret',name:'bad'}],selectedId:'missing',subscription:{configured:false}});assert.equal(r.nodes.length,1);assert.equal(r.nodes[0].name,'<img src=x onerror=alert(1)>');assert.equal(r.selectedId,'Auto');});
test('Missing cryptographic randomness fails closed',()=>{const broken=context.createVPNLogic(forge,()=>null);assert.throws(()=>broken.envelope(keys.publicKey,'set-enabled',{enabled:false},1),/ENCRYPTION_UNAVAILABLE/);});
const commands=[];
const fakeStatus={ok:true,installed:true,running:true,desiredEnabled:true,state:'running',selectedId:'Auto',activeId:'n-12345678',nodes:[{id:'n-12345678',name:'Example',type:'vless',delay:42,alive:true}],subscription:{configured:true,updatedAt:'',host:'private.example'},publicKeyPem:keys.publicKey,job:null,serverTime:Date.now()+600000};
const bridge=logic.createBridge(async(command)=>{commands.push(command);if(command.endsWith(' status'))return{success:true,content:JSON.stringify(fakeStatus)};return{success:true,content:'{"ok":true,"job":{"id":"job-1","status":"running"}}'};});
const status=await bridge.status();await bridge.request(status,'update-subscription',{url:'https://private.example/secret?token=for-test'});
test('Normal UFI helper bridge sends only fixed command plus encrypted validated argument',()=>{assert.equal(commands[0],'/data/adb/u30pro-vpn/webctl status');const m=commands[1].match(/^\/data\/adb\/u30pro-vpn\/webctl request '([A-Za-z0-9_-]+)'$/);assert.ok(m);assert.equal(commands[1].includes('private.example'),false);assert.equal(commands[1].includes('for-test'),false);assert.ok(decrypt(m[1]).issuedAt>Date.now()+590000);});
vm.runInContext(await readFile(path.join(dir,'preview-mock.js'),'utf8'),context);
const mock=context.createVPNPreviewTransport(forge,version),mockLogic=context.createVPNLogic(forge,n=>new Uint8Array(crypto.randomBytes(n))),mockBridge=mockLogic.createBridge(c=>mock.rootShell(c));
let s=await mockBridge.status();assert.equal(s.version,version);await mockBridge.request(s,'set-enabled',{enabled:false});await new Promise(r=>setTimeout(r,1250));s=await mockBridge.status();
test('Mock bridge exercises encrypted power-off and persistent desired state',()=>{assert.equal(s.running,false);assert.equal(s.desiredEnabled,false);assert.equal(s.job.status,'succeeded');});
const oldCount=s.nodes.length;await mockBridge.request(s,'update-subscription',{url:'https://fail.example/test'});await new Promise(r=>setTimeout(r,1250));s=await mockBridge.status();
test('Mock failed subscription update preserves earlier node list',()=>{assert.equal(s.job.status,'failed');assert.equal(s.nodes.length,oldCount);});
test('v2.0 dual-mode, check-health, and wifi-ap envelopes validate cleanly',()=>{
  const sm=decrypt(logic.envelope(keys.publicKey,'set-mode',{mode:'global',closeDirect:true},1700000000123));
  assert.equal(sm.action,'set-mode');assert.equal(sm.mode,'global');assert.equal(sm.closeDirect,true);
  assert.throws(()=>logic.validateAction('set-mode',{mode:'direct'}),/INVALID_INPUT/);
  const ch=decrypt(logic.envelope(keys.publicKey,'check-health',{},1700000000123));
  assert.equal(ch.action,'check-health');assert.deepEqual(Object.keys(ch).sort(),['action','issuedAt','nonce','v']);
  const wf=decrypt(logic.envelope(keys.publicKey,'set-wifi-ap',{enabled:false},1700000000123));
  assert.equal(wf.action,'set-wifi-ap');assert.equal(wf.enabled,false);
  const cs=logic.cleanStatus({ok:true,running:true,desiredEnabled:true,state:'degraded',routingMode:'global',activeMode:'global',globalTarget:'VPN',degradedReason:'exit_unreachable',nodes:[],selectedId:'Auto',subscription:{configured:true},device:{batteryPct:60,batteryTempC:33.2,socTempC:39.1,directPowerProtect:true,usbOnline:true,wifiApEnabled:false,uplinkActive:'wifi_sta',wifiStaEnabled:true,wifiStaConnected:true,wifiStaSsid:'Campus-5G',wifiStaIp:'198.51.100.4',wifiStaRssi:-54,wifiStaFirewall:true,wifiScan:[{ssid:'Campus-5G',rssi:-54,freq:5180,security:'wpa2'}],wifiSaved:[{id:0,ssid:'Campus-5G',security:'wpa2'}]}});
  assert.equal(cs.state,'degraded');assert.equal(cs.routingMode,'global');assert.equal(cs.device.batteryPct,60);assert.equal(cs.device.wifiApEnabled,false);
  assert.equal(cs.device.uplinkActive,'wifi_sta');assert.equal(cs.device.wifiStaFirewall,true);assert.equal(cs.device.wifiScan.length,1);assert.equal(cs.device.wifiSaved.length,1);
});
test('Phase 3 uplink Wi-Fi STA envelopes validate strictly',()=>{
  const su=decrypt(logic.envelope(keys.publicKey,'set-uplink',{uplink:'wifi_sta',restoreAp:false},1700000000123));
  assert.equal(su.action,'set-uplink');assert.equal(su.uplink,'wifi_sta');assert.equal(su.restoreAp,false);
  assert.throws(()=>logic.validateAction('set-uplink',{uplink:'eth0'}),/INVALID_INPUT/);
  const ws=decrypt(logic.envelope(keys.publicKey,'wifi-scan',{},1700000000123));
  assert.equal(ws.action,'wifi-scan');assert.deepEqual(Object.keys(ws).sort(),['action','issuedAt','nonce','v']);
  const wc=decrypt(logic.envelope(keys.publicKey,'wifi-connect',{ssid:'Campus 5G',security:'wpa2',password:'pass12345'},1700000000123));
  assert.equal(wc.action,'wifi-connect');assert.equal(wc.ssid,'Campus 5G');assert.equal(wc.password,'pass12345');
  assert.throws(()=>logic.validateAction('wifi-connect',{ssid:'Enterprise',security:'eap',identity:'user',password:'example'}),/INVALID_INPUT/);
  assert.throws(()=>logic.validateAction('wifi-connect',{ssid:'OpenNet',security:'open',password:'shouldfail'}),/INVALID_INPUT/);
  assert.throws(()=>logic.validateAction('wifi-connect',{ssid:'ShortPW',security:'wpa2',password:'1234'}),/INVALID_INPUT/);
  const wf=decrypt(logic.envelope(keys.publicKey,'wifi-forget',{networkId:2},1700000000123));
  assert.equal(wf.action,'wifi-forget');assert.equal(wf.networkId,2);
  assert.throws(()=>logic.validateAction('wifi-forget',{networkId:-1}),/INVALID_INPUT/);
});
test('Optional device credential stays inside the encrypted envelope and can be cleared',()=>{
  for(const password of [' leading space ','测试','']){
    const request=decrypt(logic.envelope(keys.publicKey,'set-device-password',{password},1700000000123));
    assert.equal(request.password,password);assert.equal(request.action,'set-device-password');
  }
  for(const password of [null,'a\nb','x'.repeat(257),'密'.repeat(86)])assert.throws(()=>logic.validateAction('set-device-password',{password}),/INVALID_INPUT/);
  const d=logic.cleanStatus({...fakeStatus,device:{wifiControlConfigured:true,password:'ignored'}}).device;
  assert.equal(d.wifiControlConfigured,true);assert.ok(!('password' in d));
});
console.log(JSON.stringify({passed,realDeviceCalls:0}));
