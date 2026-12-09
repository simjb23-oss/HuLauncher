# 화면 번역: i18n/dict.json 을 ui.html 끝의 <script id="i18n"> 로 넣는다 (다시 돌리면 바꿔 끼운다)
import json, re, os
here = os.path.dirname(os.path.abspath(__file__))
ui = os.path.join(here, '..', 'ui.html')
d = json.load(open(os.path.join(here, 'dict.json'), encoding='utf-8'))
d = {k: v for k, v in d.items() if v.get('en') != k}
js = r'''<script id="i18n">
(()=>{
const D=__DICT__;
const pick=()=>{const s=localStorage.hulLang;if(s)return s;const n=(navigator.language||'ko').toLowerCase();return n.startsWith('ko')?'ko':n.startsWith('zh')?'zh':'en'};
const L=pick();document.documentElement.lang=L;
const sel=document.createElement('select');sel.id='langSel';sel.title='Language';
[['ko','한국어'],['en','English'],['zh','中文']].forEach(([v,t])=>{const o=document.createElement('option');o.value=v;o.textContent=t;o.selected=v==L;sel.appendChild(o)});
sel.onchange=()=>{localStorage.hulLang=sel.value;location.reload()};
sel.style.cssText='position:fixed;top:10px;right:28px;z-index:9999;font:12px system-ui;padding:3px 6px;border-radius:8px;border:1px solid #ccc;background:#fff;color:#333;opacity:.85';
document.addEventListener('DOMContentLoaded',()=>document.body.appendChild(sel));
if(L=='ko')return;
const keys=Object.keys(D).sort((a,b)=>b.length-a.length);
const KR=/[가-힣]/;
const tr=s=>{if(!s||!KR.test(s))return s;const t=s.trim();if(D[t])return s.replace(t,D[t][L]);
 let r=s;for(const k of keys){if(r.includes(k))r=r.split(k).join(D[k][L]);if(!KR.test(r))break}return r};
window.__tr=tr;
const walk=n=>{if(n.nodeType==3){const p=n.parentNode;if(p&&(/^(SCRIPT|STYLE|TEXTAREA)$/.test(p.nodeName)||(p.closest&&p.closest('[contenteditable],.nm,.pt,[data-raw]'))))return;const v=tr(n.nodeValue);if(v!==n.nodeValue)n.nodeValue=v;return}
 if(n.nodeType!=1||n.id=='langSel'||n.tagName=='SCRIPT'||n.tagName=='STYLE')return;
 for(const a of ['placeholder','title','aria-label','value']){if(a=='value'&&!(n.tagName=='INPUT'&&/button|submit/.test(n.type)))continue;const v=n.getAttribute(a);if(v&&KR.test(v))n.setAttribute(a,tr(v))}
 for(const c of n.childNodes)walk(c)};
new MutationObserver(ms=>{for(const m of ms){if(m.type=='characterData')walk(m.target);else m.addedNodes.forEach(walk)}}).observe(document.documentElement,{subtree:true,childList:true,characterData:true});
document.addEventListener('DOMContentLoaded',()=>{walk(document.body);document.title=tr(document.title)});
for(const f of ['alert','confirm','prompt']){const o=window[f].bind(window);window[f]=(m,...a)=>o(tr(String(m)),...a)}
})();
</script>
'''.replace('__DICT__', json.dumps(d, ensure_ascii=False))
s = open(ui, encoding='utf-8').read()
s = re.sub(r'<script id="i18n">.*?</script>\n', '', s, flags=re.S)
s = s.replace('<script>', js + '<script>', 1)
open(ui, 'w', encoding='utf-8', newline='').write(s)
print('ok', len(d))
