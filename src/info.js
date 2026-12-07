/* Forklaringstekster i panelerne bliver til et lille ⓘ ved overskriften (tooltip ved mus/klik).
   Statusbeskeder ("Ingen endnu." osv.) og tekst i dialoger bliver stående. */
(function(){
  var css=document.createElement('style');
  css.textContent=
    '.ii{display:inline-grid;place-items:center;width:16px;height:16px;margin-left:6px;border-radius:50%;border:1px solid #1736b8;background:#fff;color:#1736b8;'+
      'font:italic 700 11px/1 Georgia,"Times New Roman",serif;cursor:help;padding:0;vertical-align:1px;flex:none}'+
    '.ii:hover,.ii:focus-visible,.ii[aria-expanded="true"]{background:#1736b8;color:#fff;outline:none}'+
    '.ii-hidden{display:none!important}.mod .hint{display:none!important}'+
    '.iitip{position:fixed;z-index:100;max-width:280px;background:#ffffe1;color:#111;border:1px solid #6b6b6b;box-shadow:2px 2px 4px rgba(0,0,0,.25);'+
      'padding:6px 8px;font:12px/1.4 "Segoe UI",Tahoma,sans-serif;pointer-events:none}'+
    '.iitip p{margin:0}.iitip p+p{margin-top:5px}'+
    '.toolbar .ii{margin-left:auto}';
  document.head.appendChild(css);
  var tip=document.createElement('div');tip.className='iitip';tip.hidden=true;document.body.appendChild(tip);
  var open=null;
  function show(b){var r=b.getBoundingClientRect();tip.innerHTML=b._txt.map(function(t){return '<p></p>'}).join('');
    [].forEach.call(tip.children,function(p,i){p.textContent=b._txt[i]});
    tip.hidden=false;var w=tip.offsetWidth,h=tip.offsetHeight,x=Math.min(r.left,window.innerWidth-w-8),y=r.bottom+6;
    if(y+h>window.innerHeight-6)y=r.top-h-6;tip.style.left=Math.max(6,x)+'px';tip.style.top=Math.max(6,y)+'px';
    if(open&&open!==b)open.setAttribute('aria-expanded','false');open=b;b.setAttribute('aria-expanded','true')}
  function hide(){tip.hidden=true;if(open){open.setAttribute('aria-expanded','false');open=null}}
  function icon(texts,where,before){
    var b=document.createElement('button');b.type='button';b.className='ii';b.textContent='i';b._txt=texts;
    b.setAttribute('aria-label','Forklaring: '+texts.join(' '));
    b.addEventListener('mouseenter',function(){show(b)});b.addEventListener('mouseleave',function(){if(!b._pin)hide()});
    b.addEventListener('focus',function(){show(b)});b.addEventListener('blur',function(){b._pin=false;hide()});
    b.addEventListener('click',function(e){e.preventDefault();b._pin=!b._pin;b._pin?show(b):hide()});
    if(before)where.insertBefore(b,before);else where.appendChild(b);return b}
  document.addEventListener('keydown',function(e){if(e.key==='Escape')hide()});
  document.addEventListener('scroll',hide,true);window.addEventListener('resize',hide);

  // paneler i venstre side
  [].forEach.call(document.querySelectorAll('aside .card'),function(card){
    var h=card.querySelector('h2');if(!h)return;
    var ps=[].slice.call(card.querySelectorAll(':scope > p.hint, :scope > #edEmpty > p.hint'));
    var texts=ps.map(function(p){return p.textContent.trim()}).filter(Boolean);
    if(card.querySelector('#mods'))texts.push('Hver række: klemmenavn (fx In eller IN 2.) · første nummer · antal kanaler. Antal gælder, når du trykker Enter.');
    if(!texts.length)return;
    ps.forEach(function(p){p.classList.add('ii-hidden')});
    icon(texts,h);
  });
  // elementer med data-ii (fx Reset-knappen) får et ⓘ til højre
  [].forEach.call(document.querySelectorAll('[data-ii]'),function(el){icon([el.dataset.ii],el)});
  // "Klik … / Træk …" i værktøjslinjen
  var lg=document.querySelector('.toolbar .legend');
  if(lg){var t=[].map.call(lg.children,function(c){return c.textContent.trim()}).filter(Boolean);
    if(t.length){lg.classList.add('ii-hidden');icon(t,lg.parentElement,lg)}}
})();
