function createVPNPreviewTransport(forge) {
  'use strict';
  const keys=forge.pki.rsa.generateKeyPair({bits:2048,e:0x10001});
  const state={ok:true,version:'2.2.0-rc.1',installed:true,desiredEnabled:true,running:true,state:'running',routingMode:'rule',activeMode:'rule',globalTarget:'VPN',degradedReason:'',healthCheckedAt:'',selectedId:'n-2222222222222222',activeId:'n-2222222222222222',nodes:[
    {id:'n-1111111111111111',name:'香港 · 轻量 01',type:'hysteria2',delay:39,alive:true},
    {id:'n-2222222222222222',name:'日本 · 东京 02',type:'vless',delay:58,alive:true},
    {id:'n-3333333333333333',name:'新加坡 · 标准 01',type:'hysteria2',delay:82,alive:true},
    {id:'n-4444444444444444',name:'美国 · 西海岸 03',type:'vless',delay:143,alive:true},
    {id:'n-5555555555555555',name:'英国 · 伦敦 01',type:'vless',delay:null,alive:false},
    {id:'n-6666666666666666',name:'墨尔本 · 示例 06',type:'vless',delay:null,alive:null}
  ],subscription:{configured:true,updatedAt:new Date().toISOString(),host:'subscription.example',nodeCount:6},device:{wifiControlConfigured:false,batteryPct:60,batteryStatus:'Charging',batteryTempC:32.7,socTempC:38.5,batteryCurrentMa:0,directPowerProtect:true,usbOnline:true,wifiApEnabled:true,uplinkActive:'cellular',wifiStaEnabled:false,wifiStaConnected:false,wifiStaSsid:'',wifiStaIp:'',wifiStaRssi:null,wifiStaFirewall:false,wifiScan:[],wifiSaved:[]},job:null,publicKeyPem:forge.pki.publicKeyToPem(keys.publicKey),message:''};
  let count=0;const nonces=new Set();
  function decrypt(arg){
    const padded=arg.replace(/-/g,'+').replace(/_/g,'/')+'='.repeat((4-arg.length%4)%4);
    const env=JSON.parse(forge.util.decodeUtf8(forge.util.decode64(padded)));
    const key=keys.privateKey.decrypt(forge.util.decode64(env.key),'RSA-OAEP',{md:forge.md.sha256.create(),mgf1:{md:forge.md.sha256.create()},label:'u30pro-vpn-web-v1'});
    const joined=forge.util.decode64(env.data),cipher=forge.cipher.createDecipher('AES-GCM',key);
    cipher.start({iv:forge.util.decode64(env.iv),additionalData:'u30pro-vpn-web-v1',tagLength:128,tag:forge.util.createBuffer(joined.slice(-16))});cipher.update(forge.util.createBuffer(joined.slice(0,-16)));
    if(!cipher.finish())throw Error('Authentication failed');
    const request=JSON.parse(forge.util.decodeUtf8(cipher.output.getBytes()));
    if(nonces.has(request.nonce))throw Error('Replay rejected');nonces.add(request.nonce);return request;
  }
  const copy=()=>JSON.parse(JSON.stringify({...state,serverTime:Date.now()}));
  return {state,decrypt,async rootShell(command){
    await new Promise(resolve=>setTimeout(resolve,110));
    if(command==='/data/adb/u30pro-vpn/webctl status')return {success:true,content:JSON.stringify(copy())};
    const m=command.match(/^\/data\/adb\/u30pro-vpn\/webctl request '([A-Za-z0-9_-]+)'$/);
    if(!m)return {success:false,content:'Unsupported command'};
    let r;try{r=decrypt(m[1]);}catch(_){return {success:true,content:JSON.stringify({ok:false,error:{code:'INVALID_INPUT',message:'Invalid encrypted request'}})};}
    const id='preview-job-'+(++count);state.job={id,kind:r.action,status:'running',message:r.action==='update-subscription'?'正在下载、校验并应用订阅…':r.action==='set-mode'?'正在切换路由模式…':r.action==='check-health'?'正在检测出口连通性…':'正在应用设置…'};
    setTimeout(()=>{
      if(r.action==='set-enabled'){state.desiredEnabled=r.enabled;state.running=r.enabled;state.state=r.enabled?'running':'stopped';state.activeMode=r.enabled?state.routingMode:'';}
      else if(r.action==='select'){state.selectedId=r.id;state.activeId=r.id==='Auto'?'n-2222222222222222':r.id;}
      else if(r.action==='set-mode'){state.routingMode=r.mode;if(state.running){state.activeMode=r.mode;state.globalTarget='VPN';}state.job={id,kind:r.action,status:'succeeded',message:r.mode==='global'?'已切换至全局代理模式':'已切换至规则分流模式'};return;}
      else if(r.action==='set-device-password'){state.device.wifiControlConfigured=!!r.password;}
      else if(r.action==='set-wifi-ap'){state.device.wifiApEnabled=r.enabled;if(r.enabled){state.device.wifiStaEnabled=false;state.device.wifiStaConnected=false;state.device.wifiStaFirewall=false;state.device.uplinkActive='cellular';}state.job={id,kind:r.action,status:'succeeded',message:r.enabled?'Wi-Fi 热点已开启':'Wi-Fi 热点已关闭（USB 有线继续工作）'};return;}
      else if(r.action==='set-uplink'){
        if(r.uplink==='wifi_sta'){state.device.wifiApEnabled=false;state.device.wifiStaEnabled=true;state.device.uplinkActive='none';state.device.wifiStaFirewall=true;state.job={id,kind:r.action,status:'succeeded',message:'已进入外接 Wi-Fi 模式（防火墙已隔离入站），请扫描并连接 Wi-Fi'};return;}
        state.device.wifiStaEnabled=false;state.device.wifiStaConnected=false;state.device.wifiStaSsid='';state.device.wifiStaIp='';state.device.wifiStaFirewall=false;state.device.uplinkActive='cellular';state.device.wifiApEnabled=r.restoreAp!==false;
        state.job={id,kind:r.action,status:'succeeded',message:state.device.wifiApEnabled?'已切回 5G 上行并恢复 Wi-Fi 热点':'已切回 5G 上行（纯 USB 有线模式）'};return;
      }
      else if(r.action==='wifi-scan'){state.device.wifiScan=[{ssid:'Campus-5G',rssi:-51,freq:5180,security:'wpa2'},{ssid:'Cafe-Free',rssi:-66,freq:2437,security:'open'}];state.job={id,kind:r.action,status:'succeeded',message:'已扫描到 2 个 Wi-Fi 网络'};return;}
      else if(r.action==='wifi-connect'){state.device.wifiApEnabled=false;state.device.wifiStaEnabled=true;state.device.wifiStaConnected=true;state.device.wifiStaSsid=r.ssid;state.device.wifiStaIp='198.51.100.4';state.device.wifiStaRssi=-51;state.device.wifiStaFirewall=true;state.device.uplinkActive='wifi_sta';state.device.wifiSaved=[{id:0,ssid:r.ssid,security:r.security}];state.job={id,kind:r.action,status:'succeeded',message:'已连接外接 Wi-Fi「'+r.ssid+'」（IP 198.51.100.4，防火墙已隔离入站）'};return;}
      else if(r.action==='wifi-forget'){state.device.wifiSaved=state.device.wifiSaved.filter(x=>x.id!==r.networkId);state.job={id,kind:r.action,status:'succeeded',message:'已移除保存的 Wi-Fi 网络'};return;}
      else if(r.action==='check-health'){state.healthCheckedAt=new Date().toISOString();state.state='running';state.degradedReason='';state.job={id,kind:r.action,status:'succeeded',message:'出口连通正常（204）'};return;}
      else if(r.action==='probe-nodes'){state.job={id,kind:r.action,status:'succeeded',message:'测速已完成'};return;}
      else if(r.action==='update-subscription'){
        if(r.url.includes('fail.example')){state.job={id,kind:r.action,status:'failed',message:'下载未完成，原有配置已保留。'};return;}
        state.subscription.configured=true;state.subscription.updatedAt=new Date().toISOString();if(r.url)state.subscription.host=new URL(r.url).hostname;
      }
      state.job={id,kind:r.action,status:'succeeded',message:'设置已应用。'};
    },1200);
    return {success:true,content:JSON.stringify({ok:true,job:{id,kind:r.action,status:'running'}})};
  }};
}
