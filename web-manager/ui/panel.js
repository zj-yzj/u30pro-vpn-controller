function mountVPNPanel({logic,bridge,css,hostDocument=document}) {
  if(hostDocument.getElementById('u30pro-vpn-panel')) return;
  const host=hostDocument.createElement('div');
  host.id='u30pro-vpn-panel';
  const root=host.attachShadow({mode:'open'});
  root.innerHTML=`<style>${css}</style><article class="panel" aria-label="U30 Pro VPN 管理">
    <header class="header"><div class="brand"><span class="device-icon" aria-hidden="true">${icon('router',25)}</span><div><h2>U30 Pro VPN <span class="ver-badge">@@PLUGIN_BADGE@@</span></h2><p class="subtitle">随身 Wi-Fi 与 USB-C 加密网关</p></div></div><button class="refresh" type="button" aria-label="刷新 VPN 状态">${icon('refresh',16)}<span>刷新</span></button></header>
    <div class="device-bar" hidden>
      <div class="device-pills">
        <span class="pill usb-pill"><span class="pill-dot"></span><span class="usb-text">USB 检测中</span></span>
        <span class="pill uplink-pill"><span class="uplink-text">读取上行</span></span>
        <span class="pill fw-pill" hidden>外部入站已隔离</span>
        <span class="pill bat-pill"><span class="bat-text">电量 —</span><span class="dp-badge" hidden>直供保护</span></span>
        <span class="pill temp-pill"><span class="temp-text">温度 —</span></span>
      </div>
      <button class="wifi-btn" type="button" disabled>Wi-Fi 热点</button>
    </div>
    <div class="connection">
      <div class="power-wrap"><button class="power off" type="button" aria-label="开启 VPN" disabled aria-pressed="false">${icon('power',37)}</button><span class="power-label">点击开启 VPN</span></div>
      <div class="conn-body">
        <div class="state-head">
          <p class="state-line" aria-live="polite"><span class="state-dot"></span><span class="state-text">正在读取</span></p>
          <button class="health-btn" type="button" disabled>检测出口</button>
        </div>
        <p class="state-help">正在连接设备管理服务…</p>
        <div class="route"><span>当前出口</span><strong class="route-name">—</strong><span class="global-lock" hidden>GLOBAL→VPN</span></div>
      </div>
    </div>
    <div class="mode-card" aria-label="路由模式切换">
      <div class="mode-top">
        <span class="mode-title">路由模式</span>
        <span class="mode-sync"></span>
      </div>
      <div class="mode-seg" role="radiogroup" aria-label="路由模式">
        <button class="mode-btn" type="button" role="radio" data-mode="rule" aria-checked="true" disabled><strong>规则分流</strong><span>按规则直连 · 记住节点</span></button>
        <button class="mode-btn" type="button" role="radio" data-mode="global" aria-checked="false" disabled><strong>全局代理</strong><span>默认经代理 · 记住节点</span></button>
      </div>
      <label class="close-direct-opt"><input type="checkbox" class="close-direct-chk" checked><span>切到全局时断开现有直连连接</span></label>
    </div>
    <div class="error" role="alert" hidden><span aria-hidden="true">!</span><span class="error-text"></span></div><p class="notice" role="status" hidden></p>
    <div class="tabs" role="tablist" aria-label="管理选项"><button class="tab" type="button" role="tab" id="nodes-tab" aria-controls="nodes-section" aria-selected="true">${icon('nodes',16)}节点<span class="count">0</span></button><button class="tab" type="button" role="tab" id="uplink-tab" aria-controls="uplink-section" aria-selected="false">${icon('wifi',16)}外接 Wi-Fi</button><button class="tab" type="button" role="tab" id="subscription-tab" aria-controls="subscription-section" aria-selected="false">${icon('subscription',16)}订阅</button></div>
    <section class="section" id="nodes-section" role="tabpanel" aria-labelledby="nodes-tab"><div class="node-top"><h3 class="section-title">选择网络出口</h3><div class="node-top-right"><button type="button" class="probe-all-btn" disabled>手动测速</button><span class="hint">选择后立即生效</span></div></div><label class="search">${icon('search',17)}<input type="search" placeholder="搜索节点名称" aria-label="搜索节点名称" autocomplete="off"></label><div class="node-list" role="radiogroup" aria-label="VPN 节点"><div class="empty">读取状态后显示节点</div></div></section>
    <section class="section" id="uplink-section" role="tabpanel" aria-labelledby="uplink-tab" hidden>
      <div class="subscription-meta">
        <div class="meta-row"><span>当前上行路由</span><strong class="uplink-active-val">—</strong></div>
        <div class="meta-row"><span>无线网卡角色</span><strong class="uplink-radio-val">—</strong></div>
        <div class="meta-row"><span>外部入站防火墙</span><strong class="uplink-fw-val">—</strong></div>
      </div>
      <div class="wifi-form device-credential">
        <label class="field-label" for="device-pwd">原厂管理密码 <span class="device-auth-state" role="status"></span></label>
        <p class="field-hint">仅控制热点和外接 Wi-Fi 需要。请在可信 USB 连接下填写设备原厂 WebUI 密码。设备保存认证摘要，修改原厂密码后需重新保存。</p>
        <input class="url-input" type="password" id="device-pwd" autocomplete="new-password" autocapitalize="off" spellcheck="false" maxlength="256" placeholder="与 UFI 口令分开设置">
        <div class="actions"><button type="button" class="save-device-pwd update" disabled>保存管理密码</button><button type="button" class="clear-device-pwd reuse-device" disabled>清除已保存信息</button></div>
      </div>
      <div class="uplink-actions">
        <button type="button" class="enter-sta-btn" disabled>进入外接 Wi-Fi 模式</button>
        <button type="button" class="back-5g-ap-btn" disabled>切回 5G + 恢复热点</button>
        <button type="button" class="back-5g-usb-btn" disabled>切回 5G（纯 USB）</button>
      </div>
      <p class="field-hint">连接外部 Wi-Fi 会关闭设备热点。先通过 USB 数据线确认电脑能打开此页面，再切换。支持个人网络，暂不支持 802.1X 企业认证。</p>
      <div class="sta-box">
        <div class="node-top"><h3 class="section-title">扫描与连接外部 Wi-Fi</h3><button type="button" class="scan-wifi-btn" disabled>扫描附近 Wi-Fi</button></div>
        <div class="wifi-scan-list"><p class="empty">进入外接 Wi-Fi 模式后点击「扫描附近 Wi-Fi」</p></div>
        <div class="wifi-form">
          <div class="wifi-form-row">
            <label class="field-label" for="wifi-ssid">Wi-Fi 名称 (SSID)</label>
            <input class="url-input wifi-ssid-input" id="wifi-ssid" type="text" maxlength="64" autocomplete="off" spellcheck="false" placeholder="点选上方列表或手动输入 SSID">
          </div>
          <div class="wifi-form-grid">
            <div>
              <label class="field-label" for="wifi-sec">加密方式</label>
              <select class="url-input wifi-sec-select" id="wifi-sec">
                <option value="wpa2">WPA2 / 混合</option>
                <option value="wpa3">WPA3-SAE</option>

                <option value="open">开放（无密码/弹窗）</option>
                <option value="owe">OWE 增强开放</option>
              </select>
            </div>
            <div class="wifi-pw-wrap">
              <label class="field-label" for="wifi-pw">Wi-Fi 密码</label>
              <input class="url-input wifi-pw-input" id="wifi-pw" type="password" maxlength="63" autocomplete="new-password" spellcheck="false" placeholder="8–63 字节">
            </div>
          </div>
          <div class="actions"><button type="button" class="connect-wifi-btn update" disabled>连接此外部 Wi-Fi</button></div>
        </div>
        <div class="wifi-saved-wrap" hidden>
          <h4 class="saved-title">已保存的外部 Wi-Fi</h4>
          <div class="wifi-saved-list"></div>
        </div>
      </div>
    </section>
    <section class="section" id="subscription-section" role="tabpanel" aria-labelledby="subscription-tab" hidden><div class="subscription-meta"><div class="meta-row"><span>订阅来源</span><strong class="subscription-host">尚未保存</strong></div><div class="meta-row"><span>上次更新</span><strong class="subscription-time">—</strong></div><div class="meta-row"><span>可用节点</span><strong class="subscription-count">0 个</strong></div></div><label class="field-label" for="subscription-url">订阅链接</label><input class="url-input" id="subscription-url" type="password" autocomplete="new-password" autocapitalize="off" spellcheck="false" placeholder="粘贴 HTTPS 订阅链接（支持 443 / 8443）" aria-describedby="subscription-hint"><p class="field-hint" id="subscription-hint">支持 HTTPS 443 / 8443。规则模式更新失败时会尝试直连，全局模式开启时仅经代理更新。</p><div class="actions"><button type="button" class="update" disabled>保存并更新</button><button type="button" class="reuse" disabled>更新已保存的订阅</button></div><p class="job-line" aria-live="polite"></p></section>
    <footer class="footer">${icon('check',14)}<span>设备会记住 VPN 开关、模式和节点。重启后请等状态显示「运行中」再使用。</span></footer>
  </article>`;
  const parent=hostDocument.querySelector('.container')||hostDocument.body;
  parent.prepend(host);
  const q=s=>root.querySelector(s);
  let status=null,refreshing=false,pending=false,pollTimer=null,lastJob='',pendingSince=0,destroyed=false;
  const power=q('.power'),refresh=q('.refresh'),search=q('input[type=search]'),url=q('#subscription-url'),healthBtn=q('.health-btn'),wifiBtn=q('.wifi-btn'),probeAllBtn=q('.probe-all-btn'),closeDirectChk=q('.close-direct-chk');
  const enterStaBtn=q('.enter-sta-btn'),back5gApBtn=q('.back-5g-ap-btn'),back5gUsbBtn=q('.back-5g-usb-btn'),scanWifiBtn=q('.scan-wifi-btn'),connectWifiBtn=q('.connect-wifi-btn');
  const wifiSsidInput=q('.wifi-ssid-input'),wifiSecSelect=q('.wifi-sec-select'),wifiPwInput=q('.wifi-pw-input'),wifiPwWrap=q('.wifi-pw-wrap');
  const credential=q('#device-pwd'),saveCredential=q('.save-device-pwd'),clearCredential=q('.clear-device-pwd');
  const modeBtns=Array.from(root.querySelectorAll('.mode-btn'));
  function text(el,value){el.textContent=value;}
  function showError(message){text(q('.error-text'),message);q('.error').hidden=!message;}
  function showNotice(message){text(q('.notice'),message);q('.notice').hidden=!message;}
  function isBusy(){return pending||!!(status&&status.job&&status.job.status==='running')||!!(status&&['busy','starting'].includes(status.state));}
  function updateWifiFormState(){
    const sec=wifiSecSelect.value;
    const needsPw=sec==='wpa2'||sec==='wpa3';
    wifiPwWrap.hidden=!needsPw;
    wifiPwInput.disabled=!needsPw;
    const d=status&&status.device;
    const usbOk=!!(d&&d.usbOnline===true);
    const ssidOk=wifiSsidInput.value.trim().length>0;
    const pwLen=wifiPwInput.value.length;
    const pwOk=!needsPw||(pwLen>=8&&pwLen<=63);
    connectWifiBtn.disabled=!status||isBusy()||!usbOk||!ssidOk||!pwOk||!d?.wifiControlConfigured||!d?.wifiStaEnabled;
  }
  function renderUplink(){
    const d=status&&status.device;
    const busy=isBusy();
    const usbOk=!!(d&&d.usbOnline===true);
    const staOn=!!(d&&d.wifiStaEnabled===true);
    const staConn=!!(d&&d.wifiStaConnected===true);
    const apOn=!!(d&&d.wifiApEnabled===true);
    const activeVal=d?.uplinkActive==='wifi_sta'?'外接 Wi-Fi':d?.uplinkActive==='cellular'?'蜂窝网络':'未检测到默认上行';
    text(q('.uplink-active-val'),activeVal);
    let radioText='无线关闭（纯 USB 有线）';
    if(staOn){
      radioText=staConn
        ?('外接 Wi-Fi 已连「'+(d.wifiStaSsid||'未知')+'」'+(d.wifiStaIp?' · '+d.wifiStaIp:'')+(d.wifiStaRssi!==null?' · '+d.wifiStaRssi+' dBm':''))
        :'外接 Wi-Fi 模式（等待连接）';
    }else if(apOn){
      radioText='随身 Wi-Fi 热点（AP）';
    }
    text(q('.uplink-radio-val'),radioText);
    text(q('.uplink-fw-val'),d?.wifiStaFirewall===true?'已启用 U30STA_INPUT（拦截外部入站）':'未启用（仅外接 Wi-Fi 模式开启）');
    const configured=d?.wifiControlConfigured===true;
    text(q('.device-auth-state'),configured?'已保存 · 操作时验证':'未设置');
    saveCredential.disabled=!d||busy||staOn||credential.value.length===0;
    clearCredential.disabled=!configured||busy||staOn||!apOn;
    clearCredential.title=staOn||!apOn?'请先恢复热点，再清除已保存的认证信息':'清除设备保存的原厂认证摘要';
    credential.disabled=!d||busy||staOn;
    enterStaBtn.disabled=!status||busy||!usbOk||staOn||!configured;
    enterStaBtn.title=!usbOk?'请先连接 USB-C 有线，防止切换后失联':(staOn?'当前已处于外接 Wi-Fi 模式':'关闭自身热点，切换至外部 Wi-Fi 上行并启用入站隔离');
    back5gApBtn.disabled=!configured||busy||!staOn;
    back5gUsbBtn.disabled=!status||busy||!usbOk||!staOn;
    scanWifiBtn.disabled=!status||busy||!usbOk||!staOn;
    scanWifiBtn.title=!staOn?'请先点击「进入外接 Wi-Fi 模式」再扫描':'扫描周围 2.4G / 5G Wi-Fi';
    const scanList=q('.wifi-scan-list');
    scanList.replaceChildren();
    const scans=d&&Array.isArray(d.wifiScan)?d.wifiScan:[];
    if(!staOn){
      const p=hostDocument.createElement('p');p.className='empty';text(p,'请先连接 USB，进入外接 Wi-Fi 模式后即可扫描。');scanList.append(p);
    }else if(!scans.length){
      const p=hostDocument.createElement('p');p.className='empty';text(p,'暂无扫描结果，请点击右上角「扫描附近 Wi-Fi」');scanList.append(p);
    }else{
      for(const item of scans){
        const b=hostDocument.createElement('button');b.type='button';b.className='wifi-item';b.disabled=busy;
        const left=hostDocument.createElement('span');left.className='wifi-item-ssid';text(left,item.ssid);
        const meta=hostDocument.createElement('span');meta.className='wifi-item-meta';
        const band=item.freq>=4900?'5G':(item.freq>0?'2.4G':'');
        const blocked=['eap','unsupported'].includes(item.security);
        if(blocked)b.disabled=true;
        const secLabel=blocked?'暂不支持':item.security.toUpperCase();
        text(meta,[band,secLabel,item.rssi+' dBm'].filter(Boolean).join(' · '));
        b.append(left,meta);
        b.addEventListener('click',()=>{wifiSsidInput.value=item.ssid;wifiSecSelect.value=item.security;updateWifiFormState();if(item.security==='wpa2'||item.security==='wpa3')wifiPwInput.focus();});
        scanList.append(b);
      }
    }
    const savedWrap=q('.wifi-saved-wrap');
    const savedList=q('.wifi-saved-list');
    const saved=d&&Array.isArray(d.wifiSaved)?d.wifiSaved:[];
    savedWrap.hidden=!staOn||saved.length===0;
    savedList.replaceChildren();
    for(const net of saved){
      const row=hostDocument.createElement('div');row.className='wifi-saved-row';
      const label=hostDocument.createElement('span');text(label,net.ssid+' ('+net.security.toUpperCase()+')');
      const forgetBtn=hostDocument.createElement('button');forgetBtn.type='button';forgetBtn.className='forget-btn';forgetBtn.disabled=busy;text(forgetBtn,'移除');
      forgetBtn.addEventListener('click',()=>submit('wifi-forget',{networkId:net.id}));
      row.append(label,forgetBtn);
      savedList.append(row);
    }
    updateWifiFormState();
  }
  function renderDevice(){
    const bar=q('.device-bar');
    const d=status&&status.device;
    if(!d){bar.hidden=true;return;}
    bar.hidden=false;
    const usbPill=q('.usb-pill');
    usbPill.classList.toggle('ok',d.usbOnline===true);
    text(q('.usb-text'),d.usbOnline===true?'USB 有线已连':d.usbOnline===false?'仅无线模式':'USB 未知');
    const uplinkPill=q('.uplink-pill');
    const isSta=d.uplinkActive==='wifi_sta'||d.wifiStaEnabled===true;
    uplinkPill.classList.toggle('sta',isSta);
    text(q('.uplink-text'),d.uplinkActive==='wifi_sta'?'外接 Wi-Fi':d.uplinkActive==='cellular'?'蜂窝上行':d.wifiStaEnabled?'外接待连':'未确认上行');
    q('.fw-pill').hidden=d.wifiStaFirewall!==true;
    const batParts=[];
    if(d.batteryPct!==null)batParts.push('电量 '+d.batteryPct+'%');
    text(q('.bat-text'),batParts.length?batParts.join(' '):'电量 —');
    q('.dp-badge').hidden=d.directPowerProtect!==true;
    const tParts=[];
    if(d.batteryTempC!==null)tParts.push('电池 '+d.batteryTempC.toFixed(1)+'°C');
    if(d.socTempC!==null)tParts.push('SoC '+d.socTempC.toFixed(1)+'°C');
    const maxT=Math.max(d.batteryTempC??0,d.socTempC??0);
    const tempPill=q('.temp-pill');
    tempPill.classList.toggle('warn',maxT>=42&&maxT<45);
    tempPill.classList.toggle('hot',maxT>=45);
    text(q('.temp-text'),tParts.length?tParts.join(' · '):'温度 —');
    const wifiOn=d.wifiApEnabled===true;
    wifiBtn.classList.toggle('wifi-off',!wifiOn);
    text(wifiBtn,wifiOn?'关闭 Wi-Fi 热点':'开启 Wi-Fi 热点');
    const lockOff=wifiOn&&d.usbOnline!==true;
    wifiBtn.title=lockOff?'仅在 USB 有线连接时可关闭 Wi-Fi 热点，防止失联':(wifiOn?'关闭无线热点以降低桌面有线功耗与发热':'重新开启随身 Wi-Fi 热点（如处于外接 Wi-Fi 模式将退出外接）');
    wifiBtn.disabled=!status||isBusy()||d.wifiApEnabled===null||lockOff;
    if(!d.wifiControlConfigured){text(wifiBtn,'设置热点控制');wifiBtn.title='在外接 Wi-Fi 页保存原厂密码';wifiBtn.disabled=isBusy();}
  }
  function renderControls(){
    const busy=isBusy();
    power.disabled=!status||busy;
    power.classList.toggle('off',!status?.running);
    power.setAttribute('aria-pressed',String(!!status?.desiredEnabled));
    const action=status?.desiredEnabled?'关闭':'开启';
    power.setAttribute('aria-label',action+' VPN');text(q('.power-label'),'点击'+action+' VPN');
    healthBtn.disabled=!status||busy||!status.running;
    probeAllBtn.disabled=!status||busy||!status.running||status.nodes.length===0;
    for(const mb of modeBtns){
      mb.disabled=!status||busy;
      mb.setAttribute('aria-checked',String(!!status&&mb.dataset.mode===status.routingMode));
    }
    closeDirectChk.disabled=!status||busy;
    q('#subscription-section .update').disabled=!status||busy||!url.value.trim();
    q('.reuse').disabled=!status||busy||!status.subscription.configured;
    root.querySelectorAll('.node').forEach(b=>b.disabled=!status||busy);
    refresh.disabled=refreshing;
    renderDevice();
    renderUplink();
  }
  function renderNodes(){
    const list=q('.node-list');list.replaceChildren();
    if(!status){const empty=hostDocument.createElement('p');empty.className='empty';text(empty,'请登录 UFI 后刷新状态');list.append(empty);return;}
    const needle=search.value.trim().toLocaleLowerCase();
    const items=[{id:'Auto',name:'自动选择',type:'',delay:null},...status.nodes].filter(n=>n.id==='Auto'||!needle||n.name.toLocaleLowerCase().includes(needle));
    for(const n of items){
      const b=hostDocument.createElement('button');b.type='button';b.className='node';b.setAttribute('role','radio');b.setAttribute('aria-checked',String(n.id===status.selectedId));b.disabled=isBusy();
      const radio=hostDocument.createElement('span');radio.className='radio';radio.setAttribute('aria-hidden','true');
      const detail=hostDocument.createElement('span'),name=hostDocument.createElement('span');name.className='node-name';text(name,n.name);detail.append(name);
      const sub=hostDocument.createElement('span');sub.className='node-sub';sub.style.display='block';
      const active=n.id!=='Auto'&&n.id===status.activeId;
      text(sub,n.id==='Auto'?'按最近一次手动测速结果选择最低延迟节点':(active?'正在使用':String(n.type).toUpperCase()));detail.append(sub);
      const delay=hostDocument.createElement('span');delay.className='node-delay';
      if(n.id==='Auto'){text(delay,status.selectedId==='Auto'?'已选择':'推荐');}
      else if(n.delay!==null&&n.alive!==false){text(delay,n.delay+' ms');}
      else {text(delay,n.alive===false?'暂不可用':'未测速');delay.classList.add('unavailable');}
      b.append(radio,detail,delay);b.addEventListener('click',()=>{if(n.id!==status.selectedId)submit('select',{id:n.id});});
      b.addEventListener('keydown',e=>{if(['ArrowDown','ArrowUp'].includes(e.key)){e.preventDefault();const buttons=Array.from(list.querySelectorAll('button:not(:disabled)'));const i=buttons.indexOf(b);buttons[(i+(e.key==='ArrowDown'?1:buttons.length-1))%buttons.length]?.focus();}});
      list.append(b);
    }
    if(items.length===1&&needle){const empty=hostDocument.createElement('p');empty.className='empty';text(empty,'没有找到匹配的节点');list.append(empty);}
  }
  function formatDate(input){if(!input)return'尚未更新';const date=new Date(input);return Number.isNaN(date.getTime())?'已更新':date.toLocaleString('zh-CN',{month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false});}
  function stateHelpText(){
    if(status.state==='degraded'){
      return (status.degradedReason&&logic.DEGRADED_REASONS[status.degradedReason])||'VPN 核心运行中，但检测到出口异常，请点“检测出口”或切换节点。';
    }
    if(status.state==='failed_blocked') return '核心中断，防火墙已进入阻断保护，正在自动恢复…';
    if(status.state==='check_required') return '检测到网络对象或完整性校验异常，请刷新状态或执行恢复。';
    if(status.state==='running'){
      return status.routingMode==='global'?'全局代理已开启。可按需检测出口。':'按域名与 IP 规则分流，部分流量会直连。';
    }
    if(status.state==='error') return 'VPN 未运行，请查看提示后重试。';
    if(status.desiredEnabled) return '设备正在恢复 VPN 连接';
    if(!status.subscription.configured)return '首次使用请先在「订阅」中保存 HTTPS 链接，更新成功后开启 VPN。';
    return '设备使用原来的网络转发方式';
  }
  function render(){
    if(!status)return;
    const conn=q('.connection');
    conn.classList.toggle('running',status.state==='running');
    conn.classList.toggle('degraded',status.state==='degraded');
    conn.classList.toggle('blocked',status.state==='failed_blocked'||status.state==='check_required'||status.state==='error');
    text(q('.state-text'),pending?'正在处理':logic.STATES[status.state]);
    text(q('.state-help'),stateHelpText());
    text(q('.route-name'),status.running?logic.displayNode(status):'—');
    const glock=q('.global-lock');
    glock.hidden=!(status.running&&status.activeMode==='global'&&status.globalTarget==='VPN');
    const syncText=!status.running?'重启或开启时按所选模式启动':(status.activeMode===status.routingMode?(status.activeMode==='global'?'核心已同步：全局（GLOBAL→VPN）':'核心已同步：规则分流'):'核心模式待同步');
    text(q('.mode-sync'),syncText);
    text(q('.count'),String(status.nodes.length));
    text(q('.subscription-host'),status.subscription.configured?(status.subscription.host||'已保存订阅'):'尚未保存');
    text(q('.subscription-time'),formatDate(status.subscription.updatedAt));
    text(q('.subscription-count'),status.nodes.length+' 个');
    const j=status.job;
    if(j&&j.status==='running'){q('.job-line').replaceChildren();const spin=hostDocument.createElement('span');spin.className='spinner';q('.job-line').append(spin,hostDocument.createTextNode(j.message||'设备正在处理，请稍候…'));}
    else {text(q('.job-line'),j&&j.status==='succeeded'?(j.message||'最近一次操作已完成'):j&&j.status==='failed'?logic.jobFailureMessage(j):'');}
    renderNodes();renderControls();
  }
  function schedule(ms){clearTimeout(pollTimer);if(!destroyed)pollTimer=setTimeout(()=>read(false),ms);}
  async function read(manual=false){
    if(refreshing){if(pending)schedule(500);return;}
    refreshing=true;renderControls();
    try{
      status=logic.cleanStatus(await bridge.status());
      showError('');
      if(status.job&&status.job.status!=='running'&&status.job.id!==lastJob){
        lastJob=status.job.id;
        if(pending){pending=false;showNotice(status.job.status==='succeeded'?(status.job.message||'设置已应用。'):'');}
      }
      if(status.job&&status.job.status==='failed')showError(logic.jobFailureMessage(status.job));
      if(pending&&Date.now()-pendingSince>120000){pending=false;showError('设备仍在处理，请稍后点击刷新查看结果。');}
      if(status.message&&status.job?.kind==='update-subscription')showNotice(status.message);
      render();if(isBusy()&&!hostDocument.hidden)schedule(1800);
    }catch(e){
      pending=false;clearTimeout(pollTimer);showError(logic.safeMessage(e.message));
      if(!status){text(q('.state-text'),'等待登录');text(q('.state-help'),'登录 UFI 后，点击右上角刷新。');renderNodes();}
    }finally{refreshing=false;renderControls();}
  }
  async function submit(action,data){
    if(!status||isBusy())return;
    if(action==='set-enabled'&&data.enabled&&!status.subscription.configured){selectTab('subscription');showNotice('先保存自己的 HTTPS 订阅，再开启 VPN。');url.focus();return;}
    clearTimeout(pollTimer);pending=true;pendingSince=Date.now();showError('');showNotice('');renderControls();
    try{
      await bridge.request(status,action,data);
      if(action==='update-subscription')url.value='';
      if(action==='wifi-connect')wifiPwInput.value='';
      schedule(250);render();
    }catch(e){pending=false;showError(logic.safeMessage(e.message));renderControls();}
  }
  refresh.addEventListener('click',()=>{showNotice('');read(true);});
  power.addEventListener('click',()=>submit('set-enabled',{enabled:!status.desiredEnabled}));
  healthBtn.addEventListener('click',()=>submit('check-health',{}));
  probeAllBtn.addEventListener('click',()=>submit('probe-nodes',{}));
  wifiBtn.addEventListener('click',()=>{if(!status?.device)return;if(!status.device.wifiControlConfigured){selectTab('uplink');credential.focus();return;}submit('set-wifi-ap',{enabled:!status.device.wifiApEnabled});});
  credential.addEventListener('input',renderUplink);
  saveCredential.addEventListener('click',()=>{const password=credential.value;credential.value='';if(password)submit('set-device-password',{password});});
  clearCredential.addEventListener('click',()=>{credential.value='';submit('set-device-password',{password:''});});
  enterStaBtn.addEventListener('click',()=>submit('set-uplink',{uplink:'wifi_sta',restoreAp:false}));
  back5gApBtn.addEventListener('click',()=>submit('set-uplink',{uplink:'cellular',restoreAp:true}));
  back5gUsbBtn.addEventListener('click',()=>submit('set-uplink',{uplink:'cellular',restoreAp:false}));
  scanWifiBtn.addEventListener('click',()=>submit('wifi-scan',{}));
  connectWifiBtn.addEventListener('click',()=>{
    const sec=wifiSecSelect.value;
    const payload={ssid:wifiSsidInput.value.trim(),security:sec};
    if(sec==='wpa2'||sec==='wpa3')payload.password=wifiPwInput.value;
    submit('wifi-connect',payload);
  });
  wifiSsidInput.addEventListener('input',updateWifiFormState);
  wifiPwInput.addEventListener('input',updateWifiFormState);
  wifiSecSelect.addEventListener('change',updateWifiFormState);
  for(const mb of modeBtns){
    mb.addEventListener('click',()=>{
      const target=mb.dataset.mode;
      if(!status||(target===status.routingMode&&(!status.running||status.activeMode===target)))return;
      submit('set-mode',{mode:target,closeDirect:target==='global'?closeDirectChk.checked:false});
    });
  }
  search.addEventListener('input',renderNodes);url.addEventListener('input',renderControls);
  q('#subscription-section .update').addEventListener('click',()=>submit('update-subscription',{url:url.value.trim()}));
  q('.reuse').addEventListener('click',()=>submit('update-subscription',{url:''}));
  function selectTab(which){if(which!=='uplink'){credential.value='';wifiPwInput.value='';}if(which!=='subscription')url.value='';for(const name of['nodes','uplink','subscription']){q('#'+name+'-tab').setAttribute('aria-selected',String(name===which));q('#'+name+'-section').hidden=name!==which;}renderControls();}
  q('#nodes-tab').addEventListener('click',()=>selectTab('nodes'));q('#uplink-tab').addEventListener('click',()=>selectTab('uplink'));q('#subscription-tab').addEventListener('click',()=>selectTab('subscription'));
  hostDocument.addEventListener('visibilitychange',()=>{if(hostDocument.hidden){clearTimeout(pollTimer);credential.value='';wifiPwInput.value='';url.value='';}else if(status)read(false);});
  read(false);
  return {host,root,refresh:()=>read(true),destroy(){destroyed=true;clearTimeout(pollTimer);host.remove();}};
  function icon(name,size){
    const shapes={router:'<rect x="3" y="10" width="18" height="10" rx="3"/><path d="M7 10V5m10 5V5M7 15h.01M11 15h.01M16 15h2M6 4h2m8 0h2"/>',refresh:'<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6.1 7a7 7 0 0 1 11.55-2L20 8M4 16l2.35 3A7 7 0 0 0 17.9 17"/>',power:'<path d="M12 3v8"/><path d="M7 5.7a8 8 0 1 0 10 0"/>',nodes:'<circle cx="5" cy="5" r="2"/><circle cx="19" cy="7" r="2"/><circle cx="10" cy="19" r="2"/><path d="m7 5 10 2M6 7l3 10m8-8-6 8"/>',wifi:'<path d="M5 12.55a11 11 0 0 1 14.08 0"/><path d="M8.53 16.11a6 6 0 0 1 6.95 0"/><path d="M12 20h.01"/>',subscription:'<path d="M9 8H7a4 4 0 0 0 0 8h3m5-8h2a4 4 0 0 1 0 8h-3M8 12h8"/>',search:'<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/>',check:'<path d="m5 12 4 4L19 6"/>'};
    return `<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${shapes[name]||''}</svg>`;
  }
}
