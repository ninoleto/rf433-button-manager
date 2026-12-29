/* Exercises the actual frontend controller with an in-memory DOM/API adapter.
 * No sockets, radio, webhooks or browser-layout claims. For real browser rendering
 * use ui.test.cjs separately. Only synthetic IDs and state are supplied here.
 */
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

class Element {
  constructor() { this.children=[]; this.handlers={}; this.dataset={}; this.textContent=''; this.value=''; this.hidden=false; this.disabled=false; this.open=false; }
  append(...children) { this.children.push(...children.flatMap(c => c.fragment ? c.children : [c])); }
  replaceChildren(...children) { this.children=[]; this.append(...children); }
  setAttribute(name,value) { this[name]=value; }
  addEventListener(name,handler) { (this.handlers[name] ||= []).push(handler); }
  showModal() { this.open=true; }
  close() { this.open=false; }
  focus() {}
  reset() {}
  async emit(name,target=this) { for(const handler of this.handlers[name] || []) await handler({preventDefault(){},target}); }
  async click() { if(this.disabled || this.hidden) return; for(const handler of this.handlers.click || []) await handler({preventDefault(){},target:this}); }
}

async function harness() {
  const html=fs.readFileSync(path.join(__dirname,'static/index.html'),'utf8');
  const elements=new Map([...html.matchAll(/\bid="([^"]+)"/g)].map(m=>[m[1],new Element()]));
  const el=id=>{assert.ok(elements.has(id),`Missing real HTML element: ${id}`);return elements.get(id);};
  const button={id:'fixture-button',name:'A ON',enabled:false,signature:'',identity_fields:['codes'],webhook:{url:''}};
  let state={remotes:[{id:'fixture-remote',name:'Synthetic remote',columns:2,buttons:[button]}],settings:{},receiver:{state:'connected',message:'Synthetic samples'},events:[],version:'test',learning:null,learning_notice:null,actions_paused:false};
  let devices=[]; let scanError=false;
  let network={config:{address:'127.0.0.1',http:true,http_port:8787,https:false,https_port:8788},interfaces:[],pending:null};
  const local=new Map(), sessionValues=new Map([['rfbm-token','synthetic-test-token']]);
  const calls=[];
  let timerID=0; const timers=new Map();
  const session=()=>({session_id:'fixture-session',button_id:button.id,identity_fields:['codes'],automatic:true,stage:'waiting',message:'Receiver ready. Press once.',presses:0,required:3,candidate:'',expires_at:new Date(Date.now()+180000).toISOString(),diagnostics:{}});
  const context={document:{getElementById:el,createElement:()=>new Element(),createDocumentFragment:()=>Object.assign(new Element(),{fragment:true}),querySelectorAll:()=>[],documentElement:new Element()},window:{addEventListener(){}},sessionStorage:{getItem:k=>sessionValues.get(k),setItem:(k,v)=>sessionValues.set(k,v),removeItem:k=>sessionValues.delete(k)},localStorage:{getItem:k=>local.get(k),setItem:(k,v)=>local.set(k,v)},AbortController,URL,Blob,Date,console,
    setTimeout:(fn,delay)=>{timers.set(++timerID,{fn,delay});return timerID;},clearTimeout:id=>timers.delete(id),
    fetch:async(url,options)=>{
      calls.push({url,method:options.method,body:options.body?JSON.parse(options.body):null,authorization:options.headers?.Authorization});
      if(url==='/api/manage/network') return {ok:true,json:async()=>structuredClone(network)};
      if(url==='/api/manage/token/rotate') return {ok:true,json:async()=>({token:'replacement-synthetic-test-token'})};
      if(url==='/api/manage/network/stage') {network.pending={id:'pending-fixture',config:JSON.parse(options.body),expires_at:new Date(Date.now()+180000).toISOString()};return {ok:true,json:async()=>structuredClone(network)};}
      if(url==='/api/manage/network/cancel') {network.pending=null;return {ok:true,json:async()=>({ok:true})};}
      if(url==='/api/manage/network/confirm') {network.config=network.pending.config;network.pending=null;return {ok:true,json:async()=>({ok:true})};}
      if(url==='/api/receivers') return scanError ? {ok:false,status:500,json:async()=>({error:'Scan unavailable'})} : {ok:true,json:async()=>({devices:structuredClone(devices)})};
      if(url==='/api/discovery') return {ok:true,json:async()=>structuredClone(state.inventoryFixture || {devices:[],stations:{},available:true})};
      if(url==='/api/sensors?history=1') return {ok:true,json:async()=>structuredClone(state.sensorFixture || {})};
      if(url==='/api/state') return {ok:true,json:async()=>structuredClone(state)};
      if(url==='/api/settings' && options.method==='PUT') state={...state,settings:JSON.parse(options.body)};
      else if(url==='/api/learn/start') state={...state,learning:session(),learning_notice:null,actions_paused:true};
      else if(url==='/api/inspect/start') state={...state,learning:{...session(),button_id:'',inspect_only:true},learning_notice:null,actions_paused:true};
      else if(url==='/api/learn/cancel' || url==='/api/inspect/finish') state={...state,learning:null,learning_notice:null,actions_paused:false};
      else if(url==='/api/buttons/fixture-button/reception/record') state={...state,reception_recording:{active:true,button_id:button.id,button_name:button.name,seconds_remaining:60,recognized_presses:0,packet_count:0,decoded_count:0}};
      else if(url==='/api/learn/arm') state={...state,learning:{...state.learning,stage:'waiting'}};
      else if(url==='/api/learn/confirm') state={...state,learning:null,learning_notice:null,actions_paused:true};
      else if(url==='/api/buttons/fixture-button/reception/reset') state={...state,reception:{since:new Date().toISOString(),buttons:{}}};
      else if(url==='/api/buttons/fixture-button' && options.method==='PUT') {
        const {allow_webhook_origin,...saved}=JSON.parse(options.body);
        Object.assign(button,saved);
        state.remotes[0].buttons[0]=button;
        if(allow_webhook_origin) state.settings.allowed_origins=[...(state.settings.allowed_origins || []),allow_webhook_origin];
      }
      else throw Error(`Unexpected mutation: ${url}`);
      return {ok:true,json:async()=>({ok:true})};
    }};
  vm.runInNewContext(fs.readFileSync(path.join(__dirname,'static/app.js'),'utf8'),context);
  const flush=async()=>{for(let i=0;i<20;i++) await Promise.resolve();};
  await flush();
  const refresh=async()=>{const entry=[...timers.entries()].find(([,v])=>v.delay===1000);assert.ok(entry,'poll scheduled');timers.delete(entry[0]);await entry[1].fn();await flush();};
  const refreshNetwork=async()=>{const entry=[...timers.entries()].find(([,v])=>v.delay===2000);assert.ok(entry,'network poll scheduled');timers.delete(entry[0]);await entry[1].fn();await flush();};
  return {el,calls,session,button,devices:value=>{devices=value;},scanError:value=>{scanError=value;},set:patch=>{state={...state,...patch};},network:value=>{network=value;},refreshNetwork,refresh,flush,root:context.document.documentElement,local,sessionValues};
}

test('layout and page navigation preserve selected button and unsaved fields',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  h.el('button-name').value='Unsaved kitchen name';await h.el('button-editor').emit('input');
  await h.el('layout-toggle').click();
  assert.equal(h.root.dataset.layout,'unified');assert.equal(h.local.get('rf433-layout'),'unified');
  await h.el('view-activity').click();assert.equal(h.root.dataset.view,'activity');
  await h.el('view-remotes').click();assert.equal(h.root.dataset.view,'remotes');
  await h.refresh();
  assert.equal(h.el('button-name').value,'Unsaved kitchen name');
  assert.equal(h.root.dataset.editor,'open');
  await h.el('editor-back').click();assert.equal(h.root.dataset.editor,'closed');
  await h.el('button-grid').children[0].click();assert.equal(h.root.dataset.editor,'open');
  assert.equal(h.el('button-name').value,'Unsaved kitchen name');
  assert.equal(h.calls.some(c=>c.method==='PUT' || c.method==='POST'),false);
});

test('network stage is explicit, preserves receiver settings and can be cancelled',async()=>{
  const h=await harness();
  h.network({config:{address:'127.0.0.1',http:true,http_port:8787,https:false,https_port:8788},interfaces:[{address:'192.168.50.20',interface:'eth0'}],pending:null});
  await h.el('settings-open').click();
  h.el('network-enabled').checked=true;await h.el('network-enabled').emit('change');
  await h.el('network-address-list').children[0].click();
  h.el('network-https').checked=true;h.el('network-http').checked=false;
  h.el('receiver-flex').value='unsaved decoder draft';
  await h.el('view-activity').click();await h.el('settings-open').click();
  assert.equal(h.el('receiver-flex').value,'unsaved decoder draft');
  assert.equal(h.el('network-address-label').textContent,'192.168.50.20');
  await h.el('network-form').emit('submit');
  assert.equal(h.el('network-stage').disabled,true);assert.equal(h.el('network-pending').hidden,false);
  assert.equal(h.el('network-links').children[0].href,'https://192.168.50.20:8788');
  assert.equal(h.calls.some(c=>c.url==='/api/settings' && c.method==='PUT'),false);
  await h.el('network-cancel').click();
  assert.equal(h.el('network-stage').disabled,true);assert.equal(h.el('network-address-label').textContent,'Choose a LAN or VPN address');
  assert.equal(h.el('network-enabled').checked,false);
});

test('network polling preserves drafts and requires explicit replacement of legacy dual protocol settings',async()=>{
  const h=await harness();
  const config={address:'192.168.50.20',http:true,http_port:8787,https:true,https_port:8788};
  h.network({config,interfaces:[{address:config.address,interface:'eth0'},{address:'100.64.5.1',interface:'tailscale0'}],pending:null});
  await h.el('settings-open').click();
  assert.equal(h.el('network-https').checked,true);assert.equal(h.el('network-legacy-both').hidden,false);
  assert.equal(h.calls.some(c=>c.url.endsWith('/stage')),false);
  h.el('network-https-port').value=8789;await h.el('network-form').emit('input');
  await h.refreshNetwork();assert.equal(h.el('network-https-port').value,8789);
  await h.el('network-form').emit('submit');
  const staged=h.calls.find(c=>c.url.endsWith('/stage')).body;
  assert.equal(staged.http,false);assert.equal(staged.https,true);
  assert.equal(h.el('network-fields').disabled,true);
  assert.equal(h.el('network-confirm').disabled,true,'old origin cannot confirm a new TLS origin');
  h.network({config,interfaces:[],pending:null});await h.refreshNetwork();
  assert.equal(h.el('network-https-port').value,8788);
  assert.equal(h.el('network-fields').disabled,false);assert.equal(h.el('network-stage').disabled,false);
  assert.equal(h.el('network-legacy-both').hidden,false);
});

test('turning network access off selects localhost HTTP independently of the former HTTPS choice',async()=>{
  const h=await harness();
  h.network({config:{address:'192.168.50.20',http:false,http_port:8787,https:true,https_port:8788},interfaces:[],pending:null});
  await h.el('settings-open').click();
  assert.match(h.el('network-local-urls').children[0].children[0].textContent,/^http:\/\/127\.0\.0\.1:8787$/);
  h.el('network-enabled').checked=false;await h.el('network-enabled').emit('change');
  assert.equal(h.el('network-http').disabled,true);assert.equal(h.el('network-https').disabled,true);
  const submitted=h.el('network-form').emit('submit');await h.flush();
  await h.el('confirm-yes').click();await submitted;
  const staged=h.calls.find(c=>c.url.endsWith('/stage')).body;
  assert.equal(staged.address,'127.0.0.1');assert.equal(staged.http,true);assert.equal(staged.https,false);
});

test('local network switch requires an explicit server address and never stages automatically',async()=>{
  const h=await harness();await h.el('settings-open').click();
  h.el('network-enabled').checked=true;await h.el('network-enabled').emit('change');
  assert.equal(h.el('network-address-dialog').open,true);
  assert.equal(h.calls.some(c=>c.method==='POST'),false);
  await h.el('network-form').emit('submit');
  assert.match(h.el('network-error').textContent,/LAN or VPN/);
  assert.equal(h.calls.some(c=>c.url.endsWith('/stage')),false);
});

test('touch remote picker searches and retains an unsaved editor on cancelling a change',async()=>{
  const h=await harness();
  h.set({remotes:[{id:'fixture-remote',name:'Kitchen',buttons:[h.button]},{id:'second',name:'Balcony',buttons:[]}]});await h.refresh();
  await h.el('button-grid').children[0].click();h.el('button-name').value='Draft';await h.el('button-editor').emit('input');
  await h.el('remote-picker').click();h.el('remote-picker-search').value='bal';await h.el('remote-picker-search').emit('input');
  assert.equal(h.el('remote-picker-list').children.length,1);
  const choose=h.el('remote-picker-list').children[0].click();await h.flush();
  assert.equal(h.el('confirm-dialog').open,true);await h.el('confirm-no').click();await choose;
  assert.equal(h.el('button-name').value,'Draft');assert.equal(h.el('remote-picker-dialog').open,true);
  assert.equal(h.calls.some(c=>c.method==='PUT'||c.method==='POST'),false);
});

test('token rotation requires confirmation and updates subsequent authenticated requests',async()=>{
  const h=await harness();
  await h.el('settings-open').click();
  const rotate=h.el('token-rotate').click();await h.flush();
  assert.equal(h.el('confirm-dialog').open,true);
  assert.equal(h.calls.some(c=>c.url==='/api/manage/token/rotate'),false);
  await h.el('confirm-yes').click();await rotate;await h.flush();
  assert.equal(h.el('new-management-token').type,'password');
  assert.equal(h.sessionValues.get('rfbm-token'),'replacement-synthetic-test-token');
  await h.refresh();
  assert.equal(h.calls.filter(c=>c.url==='/api/state').at(-1).authorization,'Bearer replacement-synthetic-test-token');
  await h.el('new-token-dismiss').click();assert.equal(h.el('new-management-token').value,'');
  assert.equal(h.calls.some(c=>c.url.endsWith('/test')),false);
});

test('browser controller learns without decoder setup and exposes progress, diagnostics and retry',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  await h.el('learn-start').click();
  assert.equal(h.el('learning-dialog').open,true);
  assert.equal(h.el('learning-version').textContent,'RF433 Button Manager test');
  assert.match(h.el('learning-instruction').textContent,/Press the physical button once/);
  assert.equal(h.el('webhook-test').disabled,true);
  assert.deepEqual(h.calls.filter(c=>c.method==='POST').map(c=>c.url),['/api/learn/start']);
  for(const [stage,title] of [['receiving','Transmission detected'],['analyzing','Checking the captured signal']]) {
    h.set({learning:{...h.session(),stage,diagnostics:{packets:1,pulses:144,bytes:1441,candidates:1,replays:2}}});await h.refresh();
    assert.equal(h.el('learning-instruction').textContent,title);
    assert.match(h.el('learning-diagnostics').textContent,/pulses: 144/);
    assert.equal(h.el('learning-confirm').hidden,true);
  }
  h.set({learning:null,actions_paused:true,learning_notice:{...h.session(),stage:'unsupported',message:'Measured candidates did not decode consistently.'}});await h.refresh();
  assert.equal(h.el('learning-dialog').open,true,'failure must not silently close');
  assert.match(h.el('learning-description').textContent,/did not decode/);
  assert.equal(h.el('learning-retry').disabled,true,'wait for capture cleanup');
  h.set({actions_paused:false});await h.refresh();
  await h.el('learning-retry').click();
  assert.match(h.el('learning-count').textContent,/0 of 3/);
  assert.equal(h.el('learning-retry').hidden,true);
  assert.equal(h.calls.at(-2).url,'/api/learn/start');
  assert.equal(h.calls.at(-2).body.button_id,h.button.id);
  h.set({learning:{...h.session(),stage:'ready',presses:3,message:'Three captures verified.'}});await h.refresh();
  assert.equal(h.el('learning-confirm').hidden,false);
  await h.el('learning-confirm').click();
  assert.equal(h.el('learning-dialog').open,false);
  assert.equal(h.el('webhook-test').disabled,true,'restoration remains suppressed');
  assert.equal(h.calls.some(c=>c.url==='/api/settings' || c.url.endsWith('/test')),false);
});

test('reopened browser shows useful terminal failures and cannot retry before restoration',async()=>{
  const h=await harness(); // No selected editor: status controls must still update.
  for(const [stage,title] of [['receiver_unavailable','Receiver unavailable'],['timeout','Learning session timed out'],['press_timeout','Press window timed out'],['no_capture','No pulse capture'],['malformed_capture','Malformed pulse capture'],['unsupported_modulation','No supported modulation captured'],['capture_error','Capture stream failed'],['inconsistent','Captures did not agree']]) {
    h.set({learning_notice:{...h.session(),stage,message:`Explanation for ${stage}`},actions_paused:true});await h.refresh();
    assert.equal(h.el('learning-instruction').textContent,title);
    assert.equal(h.el('learning-retry').disabled,true);
    assert.equal(h.el('learning-expiry').textContent,'');
    assert.equal(h.el('learning-confirm').hidden,true);
  }
  await h.el('learning-cancel').click();
  assert.equal(h.el('learning-dialog').open,false);
  assert.equal(h.calls.at(-2).url,'/api/learn/cancel');
});

test('unrecognized traffic keeps the same press window visible with bounded analysis',async()=>{
  const h=await harness();
  const windowExpiry=new Date(Date.now()+20000).toISOString();
  const waiting={...h.session(),window_expires_at:windowExpiry,window_analyses:1,window_analysis_limit:4,message:'Unrecognized signal ignored; waiting for your button',diagnostics:{analysis_attempts:1,rejected_captures:1,recent_rejections:[{attempt:1,press_window:1,code:'unsupported',reason:'No candidate in this recording',packets:1,bytes:72,candidates:0,replays:2}]}};
  h.set({learning:waiting,actions_paused:true});await h.refresh();
  assert.equal(h.el('learning-description').textContent,waiting.message);
  assert.match(h.el('learning-count').textContent,/0 of 3/);
  assert.match(h.el('learning-expiry').textContent,/Press window: \d+s · Session limit:/);
  assert.match(h.el('learning-diagnostics').textContent,/Capture 1, press window 1: unsupported/);
  assert.equal(h.el('learning-confirm').hidden,true);
  assert.equal(h.el('learning-arm').hidden,true);
  assert.equal(h.el('learning-retry').hidden,true);
  h.set({learning:{...waiting,window_analyses:4,message:'Background traffic used this window’s analysis budget.'}});await h.refresh();
  assert.equal(h.el('learning-instruction').textContent,'Analysis budget reached');
  assert.equal(h.el('learning-confirm').hidden,true);
  assert.equal(h.calls.some(c=>c.method==='POST'),false,'polling must never automatically rearm or confirm');
});

test('failure diagnostics retain capture evidence separately from restored reception',async()=>{
  const h=await harness();
  h.set({receiver_mode:'normal',receiver:{state:'connected',message:'Restored samples'},learning_notice:{...h.session(),stage:'malformed_capture',capture_generation:7,capture_receiver:{state:'error',message:'Capture pipe failed'},capture_receiver_at:'2026-01-01T00:00:00Z',diagnostics:{observed_packets:1,packets:0,rejected_packets:1,pulses:12,bytes:321,malformed_packets:1,failure_code:'invalid_timing',failure_reason:'Pulse row 13 contains a non-integer or negative duration',stream:{bytes:400,lines:20,json_records:1,headers:1,completed:1,closed:true}}}});
  await h.refresh();
  const text=h.el('learning-diagnostics').textContent;
  assert.match(text,/Capture receiver at failure: error — Capture pipe failed/);
  assert.match(text,/Current reception: normal reception — connected — Restored samples/);
  assert.match(text,/Packet records seen: 1; accepted for replay: 0; rejected: 1/);
  assert.match(text,/Observed pulses: 12; packet bytes: 321/);
  assert.match(text,/Stdout read: 400 bytes \/ 20 lines; JSON records: 1/);
  assert.match(text,/Failure: invalid_timing — Pulse row 13/);
  assert.match(text,/Pulse stream: closed/);
  assert.equal(h.el('learning-instruction').textContent,'Malformed pulse capture');
  assert.equal(h.el('learning-confirm').hidden,true);
});

test('pasted complete webhook URL saves with visible exact destination approval in one request',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  const url='http://192.168.50.20:8123/api/webhook/synthetic-Aa_1?key=one%2Ftwo';
  h.el('webhook-url').value=`  ${url}  `;
  await h.el('button-editor').emit('input',h.el('webhook-url'));
  assert.equal(h.el('button-save').textContent,'Save & allow destination');
  assert.match(h.el('webhook-destination-note').textContent,/http:\/\/192\.168\.50\.20:8123/);
  assert.equal(h.el('webhook-destination-note').textContent.includes('synthetic-Aa'),false,'approval shows server only, not the secret path');
  assert.equal(h.calls.some(c=>c.method==='PUT'),false,'pasting cannot change settings');
  await h.el('button-editor').emit('submit');
  const writes=h.calls.filter(c=>c.method!=='GET');
  assert.equal(writes.length,1);
  assert.equal(writes[0].url,'/api/buttons/fixture-button');
  assert.equal(writes[0].body.webhook.url,url);
  assert.equal(writes[0].body.allow_webhook_origin,'http://192.168.50.20:8123');
  assert.equal(writes[0].body.enabled,false);
  assert.equal(h.el('button-save').textContent,'Save button');
  await h.el('button-editor').emit('submit');
  assert.equal(h.calls.filter(c=>c.method==='PUT').at(-1).body.allow_webhook_origin,undefined,'known destination needs no new approval');
  assert.equal(h.calls.some(c=>c.url==='/api/settings' || c.url.endsWith('/test')),false);
});

test('Home Assistant helper accepts a complete URL independently of its base and preserves ID-only entry',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  h.el('ha-base').value='not a valid base';
  const full='https://ha.example.test:8443/api/webhook/synthetic%2Fid?key=value';
  h.el('ha-id').value=full;
  await h.el('ha-apply').click();
  assert.equal(h.el('webhook-url').value,full,'full URL must not be encoded as an ID');
  assert.equal(h.el('ha-base').value,'https://ha.example.test:8443');
  assert.equal(h.el('ha-id').value,'');
  assert.equal(h.el('webhook-method').value,'POST');
  h.el('ha-id').value='only an ID/part';
  await h.el('ha-apply').click();
  assert.equal(h.el('webhook-url').value,'https://ha.example.test:8443/api/webhook/only%20an%20ID%2Fpart');
  assert.equal(h.calls.some(c=>c.method!=='GET'),false,'helper must only fill the editor');
});

test('webhook editor rejects unsafe URLs without saving and preserves explicit origin ports',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  for(const url of ['file:///etc/passwd','http://user:secret@ha.example.test/hook','http://ha.example.test/hook#fragment','http:example.test','http://ha.example.test/line\nbreak']) {
    h.el('webhook-url').value=url;
    await h.el('button-editor').emit('submit');
    assert.equal(h.el('editor-error').hidden,false);
  }
  assert.equal(h.calls.some(c=>c.method!=='GET'),false);
  h.el('webhook-url').value='http://ha.example.test:80/api/webhook/synthetic';
  await h.el('button-editor').emit('submit');
  assert.equal(h.calls.filter(c=>c.method==='PUT').at(-1).body.allow_webhook_origin,'http://ha.example.test:80');
});

test('signal inspector works without a remote and cannot accidentally save a button',async()=>{
  const h=await harness();
  h.set({remotes:[]});await h.refresh();
  await h.el('inspect-open').click();
  assert.equal(h.el('learning-title').textContent,'Inspect signal');
  assert.equal(h.el('inspection-result').hidden,false);
  assert.equal(h.el('inspect-open').disabled,true);
  assert.match(h.el('learning-target').textContent,/without creating a remote/);
  const session={...h.session(),button_id:'',inspect_only:true,stage:'captured',presses:1,candidate:'{"model":"Synthetic","codes":["{12}a69"]}',profile:{flex_decoder:'n=Synthetic,m=OOK_PWM,s=100,l=300,r=10000,bits=12'}};
  h.set({learning:session});await h.refresh();
  assert.match(h.el('inspection-code').textContent,/\{12\}a69/);
  assert.match(h.el('inspection-verification').textContent,/1 of 3/);
  assert.match(h.el('inspection-decoder').textContent,/bits=12/);
  assert.equal(h.el('learning-confirm').hidden,true);
  h.set({learning:{...session,stage:'ready',presses:3}});await h.refresh();
  assert.equal(h.el('learning-confirm').textContent,'Finish inspection');
  assert.match(h.el('learning-description').textContent,/Nothing will be saved/);
  await h.el('learning-confirm').click();
  assert.equal(h.el('learning-dialog').open,false);
  assert.deepEqual(h.calls.filter(c=>c.method!=='GET').map(c=>c.url),['/api/inspect/start','/api/inspect/finish']);
});

test('port touch controls edit drafts only, enforce bounds and reset defaults',async()=>{
  const h=await harness();
  await h.el('settings-open').click();
  await h.el('network-http-plus').click();
  assert.equal(h.el('network-http-port').value,'8788');
  await h.el('network-http-minus').click();
  assert.equal(h.el('network-http-port').value,'8787');
  h.el('network-https-port').value='65535';await h.el('network-https-plus').click();
  assert.equal(h.el('network-https-port').value,'65535');
  h.el('network-http-port').value='1024';await h.el('network-http-minus').click();
  assert.equal(h.el('network-http-port').value,'1024');
  h.el('network-http-port').value='';await h.el('network-http-plus').click();
  assert.equal(h.el('network-http-port').value,'');
  assert.match(h.el('network-error').textContent,/1024 to 65535/);
  await h.el('network-http-reset').click();await h.el('network-https-reset').click();
  assert.equal(h.el('network-http-port').value,'8787');
  assert.equal(h.el('network-https-port').value,'8788');
  await h.el('network-http-plus').click();await h.refreshNetwork();
  assert.equal(h.el('network-http-port').value,'8788');
  assert.equal(h.calls.some(c=>c.method!=='GET'),false);
  await h.el('network-form').emit('submit');
  await h.el('network-http-plus').click();
  assert.equal(h.el('network-http-port').value,'8788');
  assert.equal(h.el('network-fields').disabled,true);
});

test('normal-use recording starts without learning, action suppression or configuration writes',async()=>{
  const h=await harness();
  h.button.signature='synthetic-saved-signal';
  h.set({reception_recording_supported:true});await h.refresh();
  await h.el('button-grid').children[0].click();
  assert.equal(h.el('recording-panel').hidden,false);
  await h.el('recording-start').click();
  assert.equal(h.el('recording-stop').hidden,false);
  assert.match(h.el('recording-status').textContent,/60s remaining/);
  assert.equal(h.el('learning-dialog').open,false);
  assert.deepEqual(h.calls.filter(c=>c.method!=='GET').map(c=>c.url),['/api/buttons/fixture-button/reception/record']);
});

test('failed inspection retries inspection rather than starting button learning',async()=>{
  const h=await harness();
  h.set({learning_notice:{...h.session(),inspect_only:true,button_id:'',stage:'press_timeout',presses:0},actions_paused:false});await h.refresh();
  assert.equal(h.el('inspection-result').hidden,false);
  assert.match(h.el('inspection-code').textContent,/No decoded candidate/);
  await h.el('learning-retry').click();
  assert.equal(h.calls.filter(c=>c.method==='POST').at(-1).url,'/api/inspect/start');
  assert.equal(h.el('learning-title').textContent,'Inspect signal');
});


test('receiver dropdown keeps selection through refresh and preserves button assignments',async()=>{
 const h=await harness();
 h.set({settings:{receiver_serial:'desk',allowed_origins:[],identity_fields:['codes']},receiver:{state:'connected',name:'Desk tuner',serial:'desk',usb_port:'1-2'},receiver_last_decoded_at:new Date().toISOString()});await h.refresh();
 assert.match(h.el('receiver-device').textContent,/Desk tuner.*Serial desk.*USB 1-2/);
 assert.match(h.el('receiver-activity').textContent,/Decoded RF signal received/);
 h.devices([{name:'Desk tuner',serial:'desk',usb_port:'1-2',selectable:true},{name:'Roof tuner',serial:'roof',usb_port:'2-1',selectable:true}]);
 await h.el('settings-open').click();
 assert.equal(h.el('receiver-serial').value,'desk');
 assert.equal(h.el('receiver-serial').children[0].disabled,true);
 await h.el('receiver-picker').click();
 assert.equal(h.el('receiver-picker-dialog').open,true);
 assert.equal(h.el('receiver-picker-list').children[0].disabled,true);
 await h.el('receiver-picker-list').children[2].click();
 assert.equal(h.el('receiver-picker-dialog').open,false);
 assert.equal(h.el('receiver-choice-label').textContent,'Roof tuner');
 await h.refresh();assert.equal(h.el('receiver-serial').value,'roof','status polling cannot discard user choice');
 await h.el('receiver-refresh').click();assert.equal(h.el('receiver-serial').value,'roof');
 await h.el('settings-form').emit('submit');
 const writes=h.calls.filter(c=>c.method==='PUT');
 assert.equal(writes.length,1);assert.equal(writes[0].body.receiver_serial,'roof');
 assert.equal(h.calls.some(c=>c.url.includes('/buttons/') || c.url.endsWith('/test')),false);
});

test('missing and duplicate receivers stay explicit and scan failure cannot overwrite selection',async()=>{
 const h=await harness();h.set({settings:{receiver_serial:'absent',allowed_origins:[]}});await h.refresh();
 h.devices([{name:'Tuner',serial:'default',usb_port:'1-2',selectable:false,reason:'Duplicate USB serial'},{name:'Tuner',serial:'default',usb_port:'1-3',selectable:false,reason:'Duplicate USB serial'}]);
 await h.el('settings-open').click();
 assert.equal(h.el('receiver-serial').value,'absent');
 assert.equal(h.el('receiver-serial').children.every(o=>o.disabled),true);
 assert.match(h.el('receiver-list-note').textContent,/Duplicate USB serial/);
 await h.el('receiver-picker').click();
 assert.equal(h.el('receiver-picker-list').children.every(o=>o.disabled),true);
 h.el('receiver-serial').value='default';await h.el('settings-form').emit('submit');
 assert.equal(h.calls.some(c=>c.method==='PUT'),false);
 h.scanError(true);await h.el('receiver-refresh').click();
 assert.equal(h.el('settings-save').disabled,true);
 assert.match(h.el('receiver-list-note').textContent,/saved receiver selection has not changed/);
});

test('receiver activity clears on disconnect and settings are blocked during capture',async()=>{
 const h=await harness();
 h.devices([{name:'Tuner',serial:'desk',selectable:true}]);
 await h.el('settings-open').click();
 h.set({receiver:{state:'disconnected',serial:'desk'},settings:{receiver_serial:'desk'},receiver_last_decoded_at:'',actions_paused:true});await h.refresh();
 assert.match(h.el('receiver-device').textContent,/not receiving/);
 assert.match(h.el('receiver-activity').textContent,/No decoded RF/);
 assert.equal(h.el('settings-save').disabled,true);
 assert.equal(h.el('receiver-serial').disabled,true);
 assert.equal(h.el('receiver-picker').disabled,true);
});

test('theme switch and toolbar stay synchronized without server writes',async()=>{
  const h=await harness();
  assert.equal(h.el('appearance-theme').checked,true);
  h.el('appearance-theme').checked=false;await h.el('appearance-theme').emit('change');
  assert.equal(h.root.dataset.theme,'light');assert.equal(h.local.get('rfbm-theme'),'light');
  assert.match(h.el('appearance-theme-status').textContent,/Light/);
  await h.el('theme-toggle').click();
  assert.equal(h.el('appearance-theme').checked,true);assert.equal(h.root.dataset.theme,'dark');
  assert.equal(h.calls.some(c=>c.method!=='GET'),false);
});

test('action touch controls preserve drafts, bounds and explicit saving',async()=>{
  const h=await harness();h.button.signature='synthetic-saved-signal';
  h.button.webhook={url:'http://localhost:8123/api/webhook/synthetic',method:'POST',timeout_ms:5000};
  h.set({reception_recording_supported:true});await h.refresh();
  await h.el('button-grid').children[0].click();
  await h.el('webhook-timeout-plus').click();
  assert.equal(h.el('webhook-timeout').value,'5100');
  assert.equal(h.el('webhook-test').disabled,true);assert.equal(h.el('recording-start').disabled,true);
  await h.refresh();assert.equal(h.el('webhook-timeout').value,'5100');
  h.el('webhook-timeout').value='30000';await h.el('webhook-timeout-plus').click();
  assert.equal(h.el('webhook-timeout').value,'30000');
  h.el('webhook-timeout').value='';await h.el('webhook-timeout-minus').click();
  assert.equal(h.el('webhook-timeout').value,'');assert.match(h.el('editor-error').textContent,/100 to 30000/);
  await h.el('webhook-timeout-reset').click();assert.equal(h.el('webhook-timeout').value,'5000');
  h.el('button-debounce').value='100';await h.el('button-debounce-minus').click();
  assert.equal(h.el('button-debounce').value,'100');
  await h.el('button-debounce-reset').click();assert.equal(h.el('button-debounce').value,'700');
  h.el('webhook-method-get').checked=true;await h.el('webhook-method-get').emit('change');
  assert.equal(h.el('webhook-method').value,'GET');assert.equal(h.el('webhook-method-post').checked,false);
  await h.refresh();assert.equal(h.el('webhook-method-get').checked,true);
  assert.equal(h.calls.some(c=>c.method!=='GET'),false,'editing must not save or send');
  h.set({actions_paused:true});await h.refresh();
  await h.el('webhook-timeout-plus').click();assert.equal(h.el('webhook-timeout').value,'5000');
  assert.equal(h.el('webhook-method-get').disabled,true);
});


test('adaptive sensitivity is explicit, preserves settings drafts and is saved with the receiver',async()=>{
  const h=await harness();
  h.set({settings:{receiver_serial:'',flex_decoder:'fixture decoder',protocols:[1],identity_fields:['codes'],allowed_origins:['http://localhost:8123']}});
  await h.refresh();await h.el('settings-open').click();
  assert.equal(h.el('sensitivity-standard').checked,true);assert.equal(h.el('sensitivity-adaptive').checked,false);
  h.el('sensitivity-adaptive').checked=true;h.el('sensitivity-standard').checked=false;
  await h.refresh();assert.equal(h.el('sensitivity-adaptive').checked,true,'poll keeps draft');
  assert.equal(h.calls.some(c=>c.method==='PUT'),false,'selection is not auto-applied');
  await h.el('settings-form').emit('submit');
  const saved=h.calls.find(c=>c.url==='/api/settings'&&c.method==='PUT').body;
  assert.equal(saved.adaptive_sensitivity,true);assert.equal(saved.flex_decoder,'fixture decoder');
  assert.deepEqual(saved.protocols,[1]);assert.deepEqual(saved.identity_fields,['codes']);
});

test('selected-button diagnostics show unavailable levels honestly and reset without saving the button',async()=>{
  const h=await harness();h.button.signature='synthetic';await h.el('button-grid').children[0].click();
  h.set({reception:{since:'2026-01-01T00:00:00Z',buttons:{'fixture-button':{presses:3,repeats:8,last_matched_at:'2026-01-01T00:00:00Z',levels:{rssi_dbfs:0,snr_db:12.5,noise_dbfs:-30}}}},receiver:{state:'connected',adaptive_sensitivity:true,noise:{dbfs:-33,at:'2026-01-01T00:00:00Z'}}});
  await h.refresh();
  assert.equal(h.el('reception-count').textContent,'3');assert.equal(h.el('reception-repeats').textContent,'8');
  assert.equal(h.el('reception-signal').textContent,'0.0 dBFS');assert.equal(h.el('reception-snr').textContent,'12.5 dB');
  assert.match(h.el('reception-last').textContent,/older reading/);assert.match(h.el('receiver-noise').textContent,/-33.0 dBFS/);
  h.el('button-name').value='Unsaved name';await h.el('button-editor').emit('input');
  await h.el('reception-reset').click();
  assert.equal(h.el('reception-count').textContent,'0');assert.equal(h.el('reception-signal').textContent,'Not available');
  assert.equal(h.el('button-name').value,'Unsaved name');assert.equal(h.calls.some(c=>c.method==='PUT'),false);
});

test('sensor navigation is read-only and preserves button drafts',async()=>{
  const h=await harness();
  await h.el('button-grid').children[0].click();
  h.el('button-name').value='Unsaved draft'; await h.el('button-editor').emit('input');
  h.set({sensorFixture:{'Nexus-T-18-1':{temperature_C:0,source:'estimate',battery_ok:false,at:new Date().toISOString(),count:1}}});
  await h.el('view-sensors').click(); await h.flush();
  assert.equal(h.root.dataset.view,'sensors');
  assert.equal(h.el('sensor-list').children.length,1);
  assert.match(JSON.stringify(h.el('sensor-list').children),/Pulse estimate/);
  assert.match(JSON.stringify(h.el('sensor-list').children),/0.0 °C/);
  assert.equal(h.calls.at(-1).method,'GET');
  assert.equal(h.calls.at(-1).url,'/api/sensors?history=1');
  await h.el('view-remotes').click();
  assert.equal(h.el('sensor-list').children.length,0);
  assert.equal(h.el('button-name').value,'Unsaved draft');
});

test('weather view recognizes calm wind and missing data, with sharing off by default',async()=>{
  const h=await harness();
  const at=new Date().toISOString();
  h.set({sensorFixture:{
    'Synthetic-7-2':{source:'rtl_433',wind_avg_km_h:0,wind_dir_deg:90,rain_mm:14.2,at,count:2},
    'Nexus-TH-22-2':{source:'estimate',temperature_C:5,humidity:82,at,count:1}
  }});
  await h.el('view-sensors').click(); await h.flush();
  const card=JSON.stringify(h.el('sensor-list').children[0]);
  assert.match(card,/0 km\/h/);
  assert.match(card,/90° E/);
  assert.match(card,/Rain counter/);
  assert.doesNotMatch(card,/Low battery|Temperature|undefined|NaN/);
  await h.el('sensor-sharing').click(); await h.flush();
  assert.equal(h.el('weather-station').children.length,1);
  assert.equal(h.el('weather-fields').children.length,3);
  assert.equal(h.el('weather-save').disabled,true);
  assert.equal(h.el('weather-download').disabled,true);
  assert.ok(h.calls.every(c=>c.method==='GET'));
});

test('discovery preselects a second station without overwriting shared aliases or writing data',async()=>{
  const h=await harness();
  const at=new Date().toISOString();
  const key='Synthetic-3-1';
  const stations={outdoor:{key:'Synthetic-1-1',fields:['humidity']},station_2:{key:'Synthetic-2-1',fields:['humidity']}};
  const devices=[{model:'Synthetic',id:'3',sensor:key,reports:1,first:at,last:at}];
  const sensorFixture=Object.fromEntries(['Synthetic-1-1','Synthetic-2-1',key].map(k=>[k,{source:'rtl_433',humidity:80,at,count:1}]));
  h.set({sensorFixture,inventoryFixture:{stations,devices,available:true,has_token:true}});
  await h.el('view-sensors').click(); await h.flush();
  await h.el('sensor-discover').click(); await h.flush();
  await h.el('sensor-inventory').children[0].children.at(-1).click(); await h.flush();
  assert.equal(h.el('weather-station').value,key);
  assert.equal(h.el('weather-name').value,'station_3');
  assert.equal(h.el('weather-save').disabled,true);
  assert.equal(h.el('weather-create').textContent,'Replace token');
  assert.ok(h.calls.every(c=>c.method==='GET'));
});
