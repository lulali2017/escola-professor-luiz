(()=>{
 let activeModule=null,moduleObserver=null;
 const floors=[['school28-partitura-predio','Fundamentos'],['school28-partitura-curso','Curso guiado'],['school28-partitura-aulas','Aulas'],['school28-partitura-recursos','Biblioteca']];
 const modules=[
  ['Fundamentos e som limpo','Conheça o instrumento, as notas e forme bons hábitos.'],['Afinação completa','Afinador, referências, ouvido e afinações alternativas.'],['Notas no braço sem decorar tudo','Pontos de referência, oitavas e intervalos.'],['Leitura musical','Cifras, tablaturas, ritmo e partitura.'],['Formação de acordes','Construa acordes em vez de decorar desenhos.'],['Pestanas e resistência','Técnica progressiva sem força excessiva.'],['Sistema CAGED','Acordes, arpejos e escalas em cinco regiões.'],['Capotraste e mudança de tom','Transposição e aproveitamento das cordas soltas.'],['Campo harmônico e funções','Relação dos acordes e suas funções.'],['Inversões e linhas de baixo','Movimento e conexões suaves entre acordes.'],['Escalas e melodias','Cinco digitações aplicadas à música.'],['Tétrades e acordes coloridos','Sétimas, nonas e aplicação harmônica.'],['Tirar músicas de ouvido','Tom, acordes, ritmo e melodia.'],['Dedilhados e polegar','Independência para estilos clássicos e populares.'],['Percussão no violão','Bumbo, caixa seca e caixa aberta.'],['Harmônicos','Sons naturais, artificiais e aplicação melódica.'],['Arranjos e fingerstyle','Baixo, harmonia, melodia, ritmo e percussão.']
 ];
 const show=id=>window.school28Show?.(id);
 function door(icon,title,text,target,n,start,extra=''){return '<button class="s49-door '+extra+(start?' s49-start':'')+'" onclick="'+(target.startsWith('js:')?target.slice(3):"school28Show('"+target+"')")+'"><strong>'+icon+' '+title+'</strong><small>'+text+'</small><span class="s49-number">'+n+'</span></button>'}
 function lift(active){const nav=document.createElement('nav');nav.className='s49-elevator s50-elevator';nav.setAttribute('aria-label','Elevador do prédio de Partituras');nav.innerHTML=floors.map((f,i)=>'<button type="button" class="'+(i===active?'active':'')+'" onclick="school28Show(\''+f[0]+'\')"><b>'+(i+1)+'º</b><span>'+f[1]+'</span>'+(i===3?'<em>VISITE: SALA 10<br>COMPLETE O COMPASSO</em>':'')+'</button>').join('')+'<small>ESCOLHA O ANDAR</small>';return nav}
 function top(subtitle){return '<div class="school28-top"><div class="school28-brand">🎼 ESCOLA PROFESSOR LUIZ<small>'+subtitle+'</small></div><button class="school28-btn" onclick="history.length>1?history.back():school28Show(\'school28-partitura-predio\')">← Retornar</button><button class="school28-btn" onclick="school28Hall()">🚪 Corredor principal</button></div>'}
 function replaceLift(page,index){if(!page)return;page.querySelectorAll(':scope > .s49-elevator').forEach(x=>x.remove());page.appendChild(lift(index))}
 function firstFloor(){const page=document.getElementById('school28-partitura-predio'),main=page?.querySelector('.s49-building');if(!main||main.dataset.s50)return;main.dataset.s50='1';main.innerHTML='<header class="s49-building-head"><small>1º ANDAR · PREPARAÇÃO</small><h1>Fundamentos do violão</h1><p>Este andar prepara corpo, instrumento e materiais antes do estudo de partitura.</p></header><p class="s50-floor-note"><b>Comece aqui:</b> entre primeiro em Postura e instrumento. Quando concluir, conheça os acessórios e suba ao 2º andar.</p><div class="s49-floor"><div class="s49-floor-title"><span>1</span><h2>Salas de preparação</h2></div><div class="s49-door-grid">'+door('🪑','Postura e instrumento','Primeira aula: escolha, tamanhos, peças, postura e preparação.','school28-orientacao',1,true)+door('🎒','Acessórios do violão','Cordas, palhetas, dedeiras, unheiras, suportes e conservação.','school28-accessories',2)+door('🌍','Sistemas musicais','Como diferentes culturas organizam notas, escalas e instrumentos.','school28-mundo',3)+'</div></div><div class="s49-stairs s50-floor-link" onclick="school28Show(\'school28-partitura-curso\')">SUBIR PARA O 2º ANDAR</div>';replaceLift(page,0)}
 function thirdLessons(){const page=document.getElementById('school28-partitura-aulas');if(!page)return;const label=page.querySelector('.s49-building-head small');if(label)label.textContent='3º ANDAR';const shell=page.querySelector('.s49-lessons-shell');shell?.querySelector('.s50-floor-nav')?.remove();shell?.insertAdjacentHTML('beforeend','<nav class="s50-floor-nav"><button onclick="school28Show(\'school28-partitura-curso\')">↓ 2º andar</button><button onclick="school28Show(\'school28-partitura-recursos\')">Subir ao 4º andar ↑</button></nav>');replaceLift(page,2)}
 function makePage(id,subtitle,index,content){const campus=document.getElementById('campusV273');if(!campus)return null;let page=document.getElementById(id);if(!page){page=document.createElement('section');page.id=id;page.className='school28-page';page.innerHTML=top(subtitle)+'<main class="s49-building">'+content+'</main>';campus.appendChild(page)}replaceLift(page,index);return page}
 function secondCourse(){const grid=modules.map((m,i)=>door('🎓',m[0],m[1],'js:s50OpenModule('+i+')',i+1,i===0,'s50-module-door')).join('');makePage('school28-partitura-curso','2º ANDAR · CURSO GUIADO',1,'<header class="s49-building-head"><small>2º ANDAR · CURRÍCULO MESTRE</small><h1>Curso guiado em novas salas</h1><p>Os 17 módulos estão separados em portas. Entre numa sala, escolha uma aula e use “Começar aula guiada”.</p></header><p class="s50-floor-note"><b>Como funciona:</b> dentro de cada módulo, abra uma aula. O Professor Luiz explica; a assistente orienta a prática; você marca a conclusão somente quando o exercício estiver limpo.</p><div class="s49-floor"><div class="s49-floor-title"><span>2</span><h2>Salas do Currículo Mestre</h2></div><div class="s49-door-grid">'+grid+'</div></div><nav class="s50-floor-nav"><button onclick="school28Show(\'school28-partitura-predio\')">↓ 1º andar</button><button onclick="school28Show(\'school28-partitura-aulas\')">Subir ao 3º andar ↑</button></nav>')}
function fourthFloor(){makePage('school28-partitura-recursos','4º ANDAR · BIBLIOTECA E LABORATÓRIOS',3,'<header class="s49-building-head"><small>4º ANDAR · PRÁTICA AUTÔNOMA</small><h1>Biblioteca, acordes e laboratórios</h1><p>Consulte partituras, acordes, repertório e desenvolva a técnica com as ferramentas da escola.</p></header><div class="s49-floor"><div class="s49-floor-title"><span>4</span><h2>Salas de consulta e prática</h2></div><div class="s49-door-grid">'+door('🔎','Biblioteca única de Partituras','Apostila, índice, repertório, Primeira Nota, áudio e metrônomo em um só lugar.','school28-repertorio-interativo',1,true)+door('📘','Apostila atualizada','Partitura e Violão Clássico: 20 aulas, imagens e práticas guiadas.','js:s50OpenApostila()',2)+door('🎼','Articulação e materiais próprios','Legato, staccato, exercícios e materiais autorizados da escola.','js:s50OpenClassicSection(\'#s28ArticulationLesson\')',3)+door('🎵','Notas graves nas cordas 6, 5 e 4','Oficina 1: leitura progressiva na primeira posição.','js:s50OpenWorkshop(0)',4)+door('🥁','Leitura rítmica e ditado','Oficina 2: pulso, subdivisão, pausas e escrita pelo ouvido.','js:s50OpenWorkshop(1)',5)+door('↕️','Intervalos melódicos e harmônicos','Oficina 3: ouvir, ler e tocar notas em sequência ou simultaneamente.','js:s50OpenWorkshop(2)',6)+door('🎶','Leitura harmonizada','Oficina 4: melodia superior apoiada por acordes.','js:s50OpenWorkshop(3)',7)+door('🎸','Dicionário de acordes','Formação, posições, inversões, CAGED, escalas e exercícios.','school28-acordes',8)+door('🖐️','Treinador de técnica','Dedilhado, polegar, partitura e tablaturas.','school28-finger-trainer',9)+door('🎯','Complete o compasso','Escolha quantas notas você toca; o aplicativo completa as demais.','js:s50OpenCompleteCompass()',10)+door('🎮','Jogo das notas','Treine nome das notas, pauta e tablatura em quatro etapas.','school28-jogo-notas',11)+door('🔄','Conversor de partituras','Abra o conversor dentro da escola para trabalhar com suas partituras.','js:s50OpenConverter()',12)+door('↗','Cursos externos','Indicações complementares com aviso de responsabilidade.','school28-cursos-externos',13)+'</div></div><nav class="s50-floor-nav"><button onclick="school28Show(\'school28-partitura-aulas\')">↓ 3º andar</button></nav>')}
 function soloRoom(){const campus=document.getElementById('campusV273');if(!campus)return null;let page=document.getElementById('school28-solo-content');if(!page){page=document.createElement('section');page.id='school28-solo-content';page.className='school28-page';page.innerHTML=top('4º ANDAR · SALA DE ESTUDO')+'<main class="s50-solo-room"><h1 id="s50SoloTitle"></h1><div id="s50SoloBody"></div></main>';campus.appendChild(page)}return page}
 function openSolo(title,content){const page=soloRoom();if(!page)return;page.querySelector('#s50SoloTitle').textContent=title;page.querySelector('#s50SoloBody').innerHTML=content;show('school28-solo-content')}
 window.s50OpenApostila=()=>openSolo('Apostila atualizada','<iframe class="s50-solo-frame" title="Apostila atualizada" src="materiais_curso/Apostila_Original_Violao_Classico_Escola_Professor_Luiz.pdf#view=FitH"></iframe>');
window.s50OpenCompleteCompass=()=>openSolo('Complete o compasso','<div class="s50-frame-loader" role="status"><span>🎼</span><b>Preparando o exercício…</b><small>Carregando as notas, o metrônomo e os controles.</small></div><iframe class="s50-solo-frame" title="Complete o compasso" src="primeira-nota-compasso/index.html?v=20261130-2" allow="autoplay" onload="this.previousElementSibling?.remove()"></iframe>');
 window.s50OpenConverter=()=>{openSolo('Conversor de partituras','<section class="s50-converter-intro"><b>🔄 Conversor de partituras</b><span>Use esta sala para abrir o conversor sem sair da Escola. O arquivo é escolhido diretamente por você no conversor.</span></section><aside id="s50ConverterHelp" class="s50-converter-help" aria-label="Ajuda do conversor"><button class="s50-converter-drag" type="button" title="Arraste para mudar de lugar">↕ Ajuda do conversor</button><button class="s50-converter-close" type="button" aria-label="Fechar aviso">×</button><b>Não carregou corretamente?</b><span>Abra em ambiente externo para usar o conversor em uma tela própria.</span><a href="https://lulali2017.github.io/conversor-partitura/" target="_blank" rel="noopener">Abrir ambiente externo ↗</a></aside><div class="s50-frame-loader" role="status"><span>🎼</span><b>Abrindo o conversor…</b><small>Se demorar alguns segundos, aguarde: a ferramenta está sendo carregada dentro desta sala.</small></div><iframe class="s50-solo-frame s50-converter-frame" title="Conversor de partituras" src="https://lulali2017.github.io/conversor-partitura/" allow="autoplay" onload="this.previousElementSibling?.remove()"></iframe>');const card=document.getElementById('s50ConverterHelp');if(!card)return;card.querySelector('.s50-converter-close').onclick=()=>card.remove();const handle=card.querySelector('.s50-converter-drag');let dx=0,dy=0,drag=false;handle.onpointerdown=e=>{drag=true;const r=card.getBoundingClientRect();dx=e.clientX-r.left;dy=e.clientY-r.top;handle.setPointerCapture?.(e.pointerId)};handle.onpointermove=e=>{if(!drag)return;card.style.left=Math.max(8,Math.min(innerWidth-card.offsetWidth-8,e.clientX-dx))+'px';card.style.top=Math.max(8,Math.min(innerHeight-card.offsetHeight-8,e.clientY-dy))+'px';card.style.right='auto';card.style.bottom='auto'};handle.onpointerup=handle.onpointercancel=()=>{drag=false}};
 window.s50OpenClassicSection=selector=>{const source=document.querySelector(selector);if(!source)return;const clone=source.cloneNode(true);clone.removeAttribute('id');clone.querySelectorAll('[id]').forEach(x=>x.removeAttribute('id'));openSolo(source.querySelector('h2,h3')?.textContent?.trim()||'Articulação e materiais próprios','<section class="s50-one-topic">'+clone.outerHTML+'</section>')};
 window.s50OpenWorkshop=index=>{const titles=['Notas graves nas cordas 6, 5 e 4','Leitura rítmica e ditado','Intervalos melódicos e harmônicos','Leitura harmonizada'],n=index+1;openSolo(titles[index]||('Oficina '+n),'<iframe class="s50-solo-frame" title="'+(titles[index]||'Oficina')+'" src="aulas_interativas/aprofundamento_teoria_pratica.html?v=20261127-2&only='+n+'#of'+n+'"></iframe>')};
 function filterActiveModule(){if(activeModule===null)return;const wanted=activeModule+1,list=[...document.querySelectorAll('#cmModules details.cm-module')];list.forEach(module=>{const number=parseInt(module.querySelector('.cm-num')?.textContent||'0',10),keep=number===wanted;module.style.setProperty('display',keep?'block':'none','important');if(keep)module.open=true})}
 function watchModules(){const host=document.getElementById('cmModules');if(!host||moduleObserver)return;moduleObserver=new MutationObserver(()=>setTimeout(filterActiveModule,0));moduleObserver.observe(host,{childList:true,subtree:true})}
 window.s50OpenModule=index=>{activeModule=index;window.s50ActiveModule=index;show('school28-aulas');setTimeout(()=>{watchModules();const search=document.getElementById('cmSearch'),filter=document.getElementById('cmFilter');if(search)search.value='';if(filter)filter.value='all';window.cmRender?.();filterActiveModule();const item=[...document.querySelectorAll('#cmModules details.cm-module')].find(module=>parseInt(module.querySelector('.cm-num')?.textContent||'0',10)===index+1);if(item){let back=document.getElementById('s50BackModules');if(!back){back=document.createElement('button');back.id='s50BackModules';back.className='school28-btn';back.textContent='← Escolher outro módulo';back.onclick=()=>{activeModule=null;window.s50ActiveModule=null;const search=document.getElementById('cmSearch');if(search)search.value='';window.cmRender?.();school28Show('school28-partitura-curso')};document.getElementById('cmModules')?.before(back)}back.style.display='inline-block';item.scrollIntoView({behavior:'smooth',block:'start'})}},180);setTimeout(filterActiveModule,500);setTimeout(filterActiveModule,1000)};
 function retarget(){document.querySelectorAll('#school28-hall button').forEach(b=>{if(/PARTITURA E VIOLÃO CLÁSSICO/i.test(b.textContent||''))b.setAttribute('onclick',"school28Show('school28-partitura-predio')")})}
 function removePartituraButtons(){document.querySelectorAll('button').forEach(button=>{if(/^\s*←?\s*(Voltar (às|as) )?Partituras\s*$/i.test(button.textContent||''))button.remove()})}
 function ensureBack(){document.querySelectorAll('.school28-page').forEach(page=>{if(page.id==='school28-hall')return;const top=page.querySelector(':scope > .school28-top');if(!top)return;let back=[...top.querySelectorAll('button')].find(b=>/Retornar|Voltar/.test(b.textContent||''));if(!back){back=document.createElement('button');back.className='school28-btn';top.insertBefore(back,[...top.querySelectorAll('button')].find(b=>/Corredor/.test(b.textContent||''))||null)}back.textContent='← Retornar à tela anterior';back.onclick=()=>history.length>1?history.back():window.school28Hall?.()});removePartituraButtons()}
 function install(){firstFloor();secondCourse();thirdLessons();fourthFloor();retarget();ensureBack();watchModules();return !!document.getElementById('school28-partitura-recursos')}
 function start(){install();let n=0,t=setInterval(()=>{install();if(++n>100)clearInterval(t)},250)}
 if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',start);else start();
})();

/* A porta do segundo andar sempre abre somente o módulo escolhido. */
(() => {
  let selected = null;
  const pageId = 'school28-aulas';

  function applyFilter() {
    const host = document.getElementById('cmModules');
    const chosen = Number(selected ?? host?.dataset.s50SelectedModule);
    if (!host || !Number.isInteger(chosen) || chosen < 0) return;
    selected = chosen;
    host.dataset.s50SelectedModule = String(chosen);
    const modules = [...host.querySelectorAll('details.cm-module')];
    modules.forEach((module, index) => {
      const keep = index === chosen;
      module.hidden = !keep;
      module.style.setProperty('display', keep ? 'block' : 'none', 'important');
      if (keep) module.open = true;
    });
  }

  function wrapRenderer() {
    const render = window.cmRender;
    if (typeof render !== 'function' || render.__singleModuleDoor) return;
    function singleModuleRender() {
      const result = render.apply(this, arguments);
      requestAnimationFrame(applyFilter);
      return result;
    }
    singleModuleRender.__singleModuleDoor = true;
    window.cmRender = singleModuleRender;
  }

  function openOnlyModule(index) {
    selected = Number(index);
    window.s50ActiveModule = selected;
    const host = document.getElementById('cmModules');
    if (host) host.dataset.s50SelectedModule = String(selected);
    /* Regra visual direta: evita que qualquer reconstrução da lista revele os outros módulos. */
    let rule = document.getElementById('s50SingleModuleRule');
    if (!rule) {
      rule = document.createElement('style');
      rule.id = 's50SingleModuleRule';
      document.head.appendChild(rule);
    }
    rule.textContent = '#cmModules[data-s50-selected-module] > details.cm-module{display:none!important}#cmModules[data-s50-selected-module="' + selected + '"] > details.cm-module:nth-of-type(' + (selected + 1) + '){display:block!important}';
    window.school28Show?.(pageId);
    setTimeout(() => {
      wrapRenderer();
      const search = document.getElementById('cmSearch');
      const filter = document.getElementById('cmFilter');
      if (search) search.value = '';
      if (filter) filter.value = 'all';
      window.cmRender?.();
      applyFilter();
      const shown = document.querySelector('#cmModules details.cm-module:not([hidden])');
      shown?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, 120);
  }

  const previous = window.s50OpenModule;
  window.s50OpenModule = index => openOnlyModule(index);

  function install() {
    wrapRenderer();
    document.querySelectorAll('#school28-partitura-curso .s50-module-door').forEach((door, index) => {
      door.onclick = event => {
        event.preventDefault();
        event.stopPropagation();
        openOnlyModule(index);
      };
      door.setAttribute('aria-label', `Abrir somente o módulo ${index + 1}`);
    });
    const back = document.getElementById('s50BackModules');
    if (back && !back.dataset.singleModuleReset) {
      back.dataset.singleModuleReset = '1';
      back.addEventListener('click', () => {
        selected = null;
        const host = document.getElementById('cmModules');
        if (host) delete host.dataset.s50SelectedModule;
      }, true);
    }
    if (!document.body.dataset.s50DoorCapture) {
      document.body.dataset.s50DoorCapture = '1';
      document.addEventListener('click', event => {
        const door = event.target.closest('#school28-partitura-curso .s50-module-door');
        if (!door) return;
        const doors = [...document.querySelectorAll('#school28-partitura-curso .s50-module-door')];
        const index = doors.indexOf(door);
        if (index < 0) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        openOnlyModule(index);
      }, true);
    }
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', install);
  else install();
  let tries = 0;
  const timer = setInterval(() => {
    install();
    if (++tries > 100) clearInterval(timer);
  }, 250);
})();
