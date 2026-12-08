/* Trækkant mellem panelerne (aside) og arbejdsområdet (main). Indsættes sidst i begge værktøjer.
   Træk = ændr bredde. Træk helt til venstre = skjul panelerne. Dobbeltklik = skjul / vis. */
(function(){
  var app=document.querySelector('.app'),side=app&&app.querySelector('aside');
  if(!app||!side)return;
  var KEY='plc-ui-side-'+(location.pathname.replace(/\W/g,'')||'x'),DEF=320,MIN=200,last=DEF;
  var st=document.createElement('style');
  st.textContent=
    '.app.split{grid-template-columns:var(--side,320px) 12px minmax(0,1fr)!important;column-gap:0!important}'+
    'html,body{height:100%;overflow:hidden}'+'.app.split{height:100vh;box-sizing:border-box;grid-template-rows:minmax(0,1fr);align-items:stretch}'+'.app.split>aside{overflow-y:auto;overflow-x:hidden;min-height:0;overscroll-behavior:contain}'+'.app.split>aside,.app.split>aside *{scrollbar-width:none}.app.split>aside::-webkit-scrollbar,.app.split>aside *::-webkit-scrollbar{display:none;width:0;height:0}'+'.app.split>main{min-height:0;overflow:hidden;display:flex;flex-direction:column}'+'.app.split>main>.toolbar{flex:none}.app.split>main>.sheet{flex:0 1 auto;min-height:0;overflow:auto;overscroll-behavior:contain}'+'.app.split>aside{grid-column:1;min-width:0}.app.split>.splitter{grid-column:2;grid-row:1}.app.split>main{grid-column:3;grid-row:1}.app.split.closed>aside{display:none!important}'+
    '.splitter{cursor:col-resize;display:flex;align-items:flex-start;justify-content:center;padding-top:40vh;user-select:none;touch-action:none}'+
    '.splitter i{display:block;width:5px;height:46px;border-left:1px solid #8a8a8a;border-right:1px solid #8a8a8a;'+
      'background:repeating-linear-gradient(#f4f4f4 0 2px,#9a9a9a 2px 4px);border-radius:1px}'+
    '.splitter:hover i,.splitter.drag i{background:repeating-linear-gradient(#fff 0 2px,#1736b8 2px 4px);border-color:#1736b8}'+
    '.app.split.closed .splitter{padding-left:2px}';
  document.head.appendChild(st);
  var h=document.createElement('div');h.className='splitter';h.title='Træk for at ændre bredden · dobbeltklik for at skjule/vise panelerne';
  h.innerHTML='<i></i>';side.after(h);app.classList.add('split');
  function set(w,save){
    w=Math.round(w);
    if(w<MIN/2){app.classList.add('closed');app.style.setProperty('--side','0px')}
    else{var mx=window.innerWidth>400?window.innerWidth-360:2000;w=Math.max(MIN,Math.min(w,Math.max(MIN,mx)));last=w;app.classList.remove('closed');app.style.setProperty('--side',w+'px')}
    if(save)try{localStorage.setItem(KEY,app.classList.contains('closed')?'0':String(w))}catch(e){}
  }
  var saved=null;try{saved=localStorage.getItem(KEY)}catch(e){}
  if(saved!==null&&!isNaN(+saved)){if(+saved===0){set(0);try{last=DEF}catch(e){}}else set(+saved)}else set(DEF);
  var drag=false,x0=0,w0=0;
  h.addEventListener('pointerdown',function(e){drag=true;x0=e.clientX;w0=app.classList.contains('closed')?0:side.getBoundingClientRect().width;
    h.setPointerCapture(e.pointerId);h.classList.add('drag');e.preventDefault()});
  h.addEventListener('pointermove',function(e){if(drag)set(w0+e.clientX-x0,false)});
  function end(e){if(!drag)return;drag=false;h.classList.remove('drag');set(app.classList.contains('closed')?0:last,true)}
  h.addEventListener('pointerup',end);h.addEventListener('pointercancel',end);
  h.addEventListener('dblclick',function(){set(app.classList.contains('closed')?last:0,true)});
})();
/* Fold-knap i øverste højre hjørne af hvert panel i venstre side (huskes pr. værktøj). */
(function(){
  var cards=[].slice.call(document.querySelectorAll('aside .card'));if(!cards.length)return;
  var KEY='plc-ui-fold-'+(location.pathname.replace(/\W/g,'')||'x'),st=[];
  try{st=JSON.parse(localStorage.getItem(KEY)||'[]')||[]}catch(e){st=[]}
  function save(){var a=[];cards.forEach(function(c,i){if(c.classList.contains('folded'))a.push(i)});
    try{localStorage.setItem(KEY,a.length?JSON.stringify(a):'')}catch(e){}}
  cards.forEach(function(c,i){
    var b=document.createElement('button');b.type='button';b.className='cfold';
    function upd(){var f=c.classList.contains('folded');b.textContent=f?'▸':'▾';b.title=f?'Vis panelet':'Fold panelet sammen';b.setAttribute('aria-expanded',String(!f))}
    if(st.indexOf(i)>=0)c.classList.add('folded');upd();
    b.addEventListener('click',function(){c.classList.toggle('folded');upd();save()});
    var h=c.querySelector('h2');if(h)h.addEventListener('dblclick',function(){b.click()});
    c.appendChild(b);
  });
})();

/* Zoom af arbejdsområdet: − og + øverst til højre (svage, tydelige ved mus-over, % vises kun ved mus-over).
   Ctrl + scroll over arbejdsområdet zoomer omkring musen. Kun visning – billede og fil er uændrede.
   "100 %" er lidt længere ude end tegningens rigtige størrelse (BASE), så man har bedre overblik. */
(function(){
  var sheet=document.getElementById('sheet'),main=sheet&&sheet.closest('main');
  if(!sheet||!main)return;
  var BASE=0.85,MIN=30,MAX=300,STEP=10,KEY='plc-ui-zoom-'+(location.pathname.replace(/\W/g,'')||'x'),pct=100;
  try{var v=parseInt(localStorage.getItem(KEY));if(v>=MIN&&v<=MAX)pct=v}catch(e){}
  var st=document.createElement('style');
  st.textContent=
    '#sheet>*{zoom:var(--plcz,1)}main{position:relative}'+
    '.plczoom{position:absolute;z-index:6;display:flex;align-items:center;gap:0;background:#fff;border:1px solid #8d9094;border-radius:3px;opacity:.4;transition:opacity .15s;user-select:none;box-shadow:0 1px 3px rgba(0,0,0,.2)}'+
    '.plczoom:hover{opacity:1}'+
    '.plczoom button{width:26px;height:24px;border:0;background:none;font:16px/1 "Segoe UI",sans-serif;color:#222;cursor:pointer;padding:0}'+
    '.plczoom button:hover{background:#e3e6ea}'+
    '.plczoom span{display:none;min-width:44px;text-align:center;font:12px "Segoe UI",sans-serif;color:#222;cursor:pointer;border-left:1px solid #ccc;border-right:1px solid #ccc;line-height:24px}'+
    '.plczoom:hover span{display:block}';
  document.head.appendChild(st);
  var box=document.createElement('div');box.className='plczoom';
  box.innerHTML='<button type="button" data-z="-1" title="Zoom ud (Ctrl + scroll)" aria-label="Zoom ud">−</button><span title="Klik = 100 %">100 %</span><button type="button" data-z="1" title="Zoom ind (Ctrl + scroll)" aria-label="Zoom ind">+</button>';
  main.appendChild(box);
  var lbl=box.querySelector('span');
  function place(){box.style.top=(sheet.offsetTop+8)+'px';box.style.right=(main.clientWidth-sheet.offsetLeft-sheet.clientWidth+8)+'px'}
  function z(){return pct/100*BASE}
  function apply(np,mx,my){
    np=Math.max(MIN,Math.min(MAX,Math.round(np)));
    var old=z(),cs=getComputedStyle(sheet),pl=parseFloat(cs.paddingLeft)||0,pt=parseFloat(cs.paddingTop)||0;
    if(mx==null){mx=sheet.clientWidth/2;my=sheet.clientHeight/2}
    var px=(sheet.scrollLeft+mx-pl)/old,py=(sheet.scrollTop+my-pt)/old;
    pct=np;sheet.style.setProperty('--plcz',z());lbl.textContent=pct+' %';
    try{localStorage.setItem(KEY,String(pct))}catch(e){}
    if(window.__plcZoomChanged)window.__plcZoomChanged();
    sheet.scrollLeft=px*z()+pl-mx;sheet.scrollTop=py*z()+pt-my;place();
  }
  window.__plcZoom=function(){return z()};
  box.addEventListener('click',function(e){var b=e.target.closest('[data-z]');
    if(b)apply(pct+STEP*(+b.dataset.z));else if(e.target===lbl)apply(100)});
  main.addEventListener('wheel',function(e){if(!e.ctrlKey)return;e.preventDefault();
    var r=sheet.getBoundingClientRect();apply(pct+(e.deltaY<0?STEP:-STEP),e.clientX-r.left,e.clientY-r.top)},{passive:false});
  sheet.style.setProperty('--plcz',z());lbl.textContent=pct+' %';
  place();window.addEventListener('resize',place);
  if(window.ResizeObserver)new ResizeObserver(place).observe(sheet);
  if(window.__plcZoomChanged)window.__plcZoomChanged();
})();
