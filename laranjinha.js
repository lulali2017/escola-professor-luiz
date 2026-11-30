/* Laranjinha: assistente local, sem custo e sem envio de dados a servidores. */
(()=>{
  if(window.__laranjinhaLoaded)return; window.__laranjinhaLoaded=true;
  const KEY='escola_laranjinha_memoria_v1';
  const POSITION_KEY='escola_laranjinha_posicao_v1';
  const SIZE_KEY='escola_laranjinha_tamanho_v2';
  const VOICE_KEY='escola_laranjinha_voz_v1';
  let memoria=[];
  /* Índice local dos ambientes da própria escola: não envia perguntas nem
     dados do aluno para fora do aplicativo. */
  const scriptUrl=document.currentScript?.src||location.href;
  const appRoot=new URL('./',scriptUrl);
  const localCopyStyle=document.createElement('style');
  localCopyStyle.textContent='.school-local-copy-offer .school-copy-choices{display:flex!important;flex-direction:row!important;justify-content:flex-start!important;align-items:stretch!important;gap:10px;margin:14px 0!important;padding:2px 2px 12px!important;max-width:100%;overflow-x:auto;overflow-y:hidden;overscroll-behavior-x:contain;scrollbar-width:thin;text-align:left;-webkit-overflow-scrolling:touch}.school-local-copy-offer .school-copy-choice{display:grid!important;grid-template-columns:18px 1fr!important;grid-template-rows:auto auto;align-items:start;gap:4px 8px;flex:0 0 150px!important;min-width:150px;min-height:126px;margin:0!important;padding:10px!important;border:1px solid #bdd4ca;border-radius:12px;background:#f2f8f4;color:#173f36!important;cursor:pointer;font-size:12px!important;line-height:1.18}.school-local-copy-offer .school-copy-choice input{grid-row:1/3;width:16px!important;height:16px!important;margin:3px 0!important;accent-color:#126050}.school-local-copy-offer .school-copy-choice span{min-width:0}.school-local-copy-offer .school-copy-choice b{display:block;margin:0!important;font-size:14px!important;line-height:1.15!important;word-break:normal}.school-local-copy-offer .school-copy-choice small{display:block;margin:4px 0 0!important;font-size:10px!important;line-height:1.2!important}.school-local-copy-offer .school-copy-choice em{grid-column:2;font-style:normal;font-weight:800;color:#8a5417;white-space:nowrap;font-size:10px}.school-copy-space{padding:10px 12px;border-radius:10px;background:#eef5f1;font-size:14px!important}.school-copy-progress{width:100%;height:12px;accent-color:#126050}.school-copy-status{min-height:20px;text-align:center!important;font-size:13px!important;color:#245d4f}@media(max-width:600px){.school-local-copy-offer section{max-height:calc(100vh - 24px);overflow:auto;padding:16px!important}.school-local-copy-offer .school-copy-choice{flex-basis:138px!important;min-width:138px;min-height:116px}.school-local-copy-offer .school-copy-choices{margin-left:-2px!important;margin-right:-2px!important}}';
  document.head.appendChild(localCopyStyle);
  const catStyle=document.createElement('style');
  catStyle.textContent=`
    .laranjinha-launcher{right:24px!important;bottom:235px!important;width:94px!important;height:94px!important;padding:0!important;overflow:hidden!important;background:#fffaf0!important;border-radius:50%!important}
    .laranjinha-launcher img{width:100%;height:100%;display:block;object-fit:cover;transform:scale(1.18);transition:transform .35s ease,filter .35s ease}
    .laranjinha-launcher:hover img,.laranjinha-launcher.is-awake img{transform:scale(1.3);filter:brightness(1.1)}
    .laranjinha-launcher.is-awake{animation:laranjinha-awake .7s ease both}
    .laranjinha-cat{overflow:hidden!important;background:#fffaf0!important}
    .laranjinha-cat img{width:100%;height:100%;display:block;object-fit:cover;transform:scale(1.16)}
    .laranjinha-size-controls{position:fixed;right:18px;top:88px;z-index:2147482001;display:flex;align-items:center;gap:6px;padding:5px 7px;border:2px solid #efb73d;border-radius:16px;background:#123e38;color:#fff7df;box-shadow:0 5px 16px #0006;font-size:12px;font-weight:900;white-space:nowrap}
    .laranjinha-size-controls button{width:30px;height:30px;border:0;border-radius:9px;background:#fff7df;color:#16463b;font-size:21px;font-weight:900;line-height:1;cursor:pointer}
    .laranjinha-size-controls button:hover{background:#ffd36b}
    @keyframes laranjinha-awake{0%{transform:scale(.86)}60%{transform:scale(1.12)}100%{transform:scale(1)}}
    @media(max-width:900px){.laranjinha-launcher{right:15px!important;bottom:220px!important;width:82px!important;height:82px!important}}
    @media(max-width:900px){.laranjinha-size-controls{right:10px;top:70px}.laranjinha-size-controls button{width:28px;height:28px}}
    @media(max-width:430px){.laranjinha-launcher{right:12px!important;bottom:205px!important;width:64px!important;height:64px!important}}
    @media(max-width:430px){.laranjinha-size-controls{right:7px;top:58px;padding:3px;font-size:10px}.laranjinha-size-controls button{width:25px;height:25px;font-size:18px}}
  `;
  document.head.appendChild(catStyle);
  const schoolPages=['index.html','aulas_interativas/aprofundamento_teoria_pratica.html','primeira-nota/index.html','primeira-nota-compasso/index.html','treinador-dedilhado/index.html','repertorio-interativo/index.html'];
  let schoolIndex='';
  Promise.all(schoolPages.map(async path=>{
    try{
      const response=await fetch(new URL(path,appRoot),{cache:'force-cache'});
      if(!response.ok)return '';
      const html=await response.text();
      return new DOMParser().parseFromString(html,'text/html').body?.innerText||'';
    }catch(_){return ''}
  })).then(parts=>{schoolIndex=parts.join(' ').replace(/\s+/g,' ')});
  try{memoria=JSON.parse(localStorage.getItem(KEY)||'[]')}catch(_){memoria=[]}
  const clean=value=>String(value||'').replace(/[<>]/g,'').trim();
  const save=()=>localStorage.setItem(KEY,JSON.stringify(memoria.slice(-120)));
  function corpus(){
    const parts=[document.body?.innerText||''];
    document.querySelectorAll('iframe').forEach(frame=>{try{parts.push(frame.contentDocument?.body?.innerText||'')}catch(_){}});
    return (parts.join(' ')+' '+schoolIndex).replace(/\s+/g,' ');
  }
  function findInSchool(question){
    const words=question.toLocaleLowerCase('pt-BR').split(/[^\p{L}\p{N}]+/u).filter(word=>word.length>2);
    if(!words.length)return '';
    let best='',bestScore=0;
    for(const sentence of corpus().split(/[.?!]\s+/)){
      const score=words.reduce((n,word)=>n+(sentence.toLocaleLowerCase('pt-BR').includes(word)?1:0),0);
      if(score>bestScore&&sentence.length>32&&sentence.length<600){best=sentence.trim();bestScore=score}
    }
    return best;
  }
  function explainInSchool(question){
    const original=clean(question), normalized=original.toLocaleLowerCase('pt-BR');
    const topic=original.replace(/^(o que( é| sao)?|para que serve|como usar|onde usar|explique|me explique)\s+/i,'').trim()||'este assunto';
    const hit=findInSchool(original);
    const basics={
      nota:'Uma nota musical é um som com altura definida. No violão, ela aparece quando uma corda vibra solta ou pressionada em uma casa.',
      ritmo:'Ritmo organiza a duração dos sons e dos silêncios. Ele mostra quando cada nota começa e quanto tempo ela permanece.',
      compasso:'Compasso é o grupo regular de pulsos da música. Em 4/4, por exemplo, cada grupo reúne quatro tempos.',
      cifra:'Cifra é o nome abreviado do acorde, como C, Am ou G7. Ela indica qual harmonia deve acompanhar a música.',
      tablatura:'Tablatura mostra em qual corda e em qual casa tocar. É uma leitura prática do braço do violão.',
      pestana:'Pestana é quando um dedo, normalmente o indicador, pressiona duas ou mais cordas ao mesmo tempo.',
      acorde:'Acorde é a união de notas tocadas juntas. Ele cria a base harmônica sobre a qual a melodia pode acontecer.',
      escala:'Escala é uma sequência organizada de notas. Ela ajuda a localizar sons, formar melodias e entender acordes.',
      afinacao:'Afinação é o ajuste da altura das cordas para que cada uma produza a nota esperada.',
      dedilhado:'Dedilhado é a organização dos dedos da mão direita para tocar cordas em sequência, com controle de volume e ritmo.',
      palheta:'Palheta é uma peça segurada entre polegar e indicador para atacar as cordas com mais definição e volume.'
    };
    const key=Object.keys(basics).find(item=>normalized.includes(item));
    const definition=key?basics[key]:'Este é um conceito musical que deve ser entendido primeiro pelo som, depois pela leitura e pela prática lenta no instrumento.';
    const use=key==='nota'?'Serve para formar melodias, acordes e para você saber qual som produzir no violão.':key==='cifra'?'Serve para acompanhar canções e trocar acordes no momento certo.':key==='tablatura'?'Serve para aprender músicas visualizando exatamente a corda e a casa.':key==='compasso'||key==='ritmo'?'Serve para manter a música organizada e tocar junto com outras pessoas.':'Serve para tocar com mais segurança, entender a música e praticar com objetivo.';
    const practice=key==='nota'?'Comece pelas cordas soltas e diga o nome do som antes de tocar.':key==='cifra'?'Monte um acorde simples, toque quatro pulsos lentos e só depois troque para o próximo.':key==='tablatura'?'Leia uma posição por vez: corda, casa e duração.':key==='ritmo'||key==='compasso'?'Bata o pé no pulso, conte em voz baixa e toque devagar com metrônomo.':'Procure a aula relacionada na escola, faça o exemplo devagar e repita até o som sair limpo.';
    const source=hit?'\n\nNa escola encontrei também:\n“'+hit+'”':'';
    return 'Sobre '+topic+':\n\nO que é: '+definition+'\n\nPara que serve: '+use+'\n\nComo e onde usar: '+practice+source+'\n\nSe quiser, posso ampliar este assunto na internet.';
  }
  /* Cópia local do aluno: reúne o progresso e preferências deste navegador. */
  const BACKUP_READY='escola_professor_luiz_copia_local_v1';
  const BACKUP_DISMISSED='escola_professor_luiz_copia_local_nao_perguntar_v1';
  const BACKUP_GROUPS='escola_professor_luiz_copia_grupos_v1';
  const BACKUP_REVISION='escola_professor_luiz_copia_revisao_v1';
  /* Altere este código sempre que houver arquivos novos para a cópia local. */
  const LOCAL_COPY_REVISION='2026-11-30-1';
  const DB_NAME='escola-professor-luiz-dados-locais';
  const OFFLINE_GROUPS={essencial:{nome:'Escola e aulas essenciais',mb:10,detalhe:'corredores, portas, aulas e funcionamento básico'},visuais:{nome:'Imagens e personagens',mb:58,detalhe:'fotos, ilustrações, avatares e ambientes'},partituras:{nome:'Biblioteca de partituras',mb:42,detalhe:'acervo de partituras e arquivos para tocar'},materiais:{nome:'Apostilas e materiais de consulta',mb:30,detalhe:'materiais didáticos disponíveis na escola'}};
  const DOWNLOAD_PACKAGES={essencial:{file:'escola-essencial.zip',label:'Escola e aulas essenciais',size:'12,9 MB'},visuais:{file:'imagens-e-personagens.zip',label:'Imagens e personagens',size:'56,9 MB'},partituras:{file:'biblioteca-de-partituras.zip',label:'Biblioteca de partituras',size:'40,7 MB'},materiais:{file:'apostilas-e-materiais.zip',label:'Apostilas e materiais',size:'27,9 MB'}};
  const mb=value=>Math.max(0,Math.round(value/104857.6)/10);
  async function storageInfo(){try{const data=await navigator.storage?.estimate?.();return data?.quota?{livre:Math.max(0,data.quota-(data.usage||0)),quota:data.quota,uso:data.usage||0}:null}catch(_){return null}}
  async function prepareOffline(groups=['essencial'],progress=()=>{}){if(!('serviceWorker'in navigator))return false;try{const registration=await navigator.serviceWorker.register(new URL('offline.js',appRoot));await navigator.serviceWorker.ready;const worker=registration.active||registration.waiting||registration.installing||navigator.serviceWorker.controller;if(!worker)return false;return await new Promise(resolve=>{const channel=new MessageChannel();const timeout=setTimeout(()=>resolve(false),60000);channel.port1.onmessage=event=>{const data=event.data||{};if(data.type==='OFFLINE_PROGRESS')progress(data);if(data.type==='OFFLINE_DONE'){clearTimeout(timeout);resolve(data.ok!==false)}};worker.postMessage({type:'CACHE_SELECTION',groups},[channel.port2])})}catch(_){return false}}
  async function offlineManifest(groups=['essencial']){if(!('serviceWorker'in navigator))return [];try{const registration=await navigator.serviceWorker.ready;const worker=registration.active||registration.waiting||registration.installing||navigator.serviceWorker.controller;if(!worker)return [];return await new Promise(resolve=>{const channel=new MessageChannel(),timeout=setTimeout(()=>resolve([]),30000);channel.port1.onmessage=event=>{const data=event.data||{};if(data.type==='OFFLINE_MANIFEST'){clearTimeout(timeout);resolve(data.ok?data.files||[]:[])}};worker.postMessage({type:'OFFLINE_MANIFEST',groups},[channel.port2])})}catch(_){return []}}
  async function copySelectedFiles(root,groups=['essencial'],progress=()=>{}){const files=await offlineManifest(groups),content=await root.getDirectoryHandle('Escola Professor Luiz - conteudo offline',{create:true});let done=0,failed=0;for(const url of files){try{const parsed=new URL(url),parts=parsed.pathname.split('/').filter(Boolean).map(part=>decodeURIComponent(part));const filename=parts.pop()||'arquivo';let target=content;for(const part of parts)target=await target.getDirectoryHandle(part.replace(/[<>:"|?*]/g,'_'),{create:true});const response=await fetch(url,{cache:'reload'});if(!response.ok)throw new Error('download');const handle=await target.getFileHandle(filename.replace(/[<>:"|?*]/g,'_'),{create:true}),writer=await handle.createWritable();await writer.write(await response.arrayBuffer());await writer.close()}catch(_){failed++}done++;progress({done,total:files.length,failed})}return {done,total:files.length,failed}}
  function db(mode,value){return new Promise(resolve=>{try{const req=indexedDB.open(DB_NAME,1);req.onupgradeneeded=()=>req.result.createObjectStore('config');req.onsuccess=()=>{const tx=req.result.transaction('config',mode==='put'?'readwrite':'readonly'),store=tx.objectStore('config');if(mode==='put'){store.put(value,'pasta');tx.oncomplete=()=>resolve(true)}else{const get=store.get('pasta');get.onsuccess=()=>resolve(get.result||null);get.onerror=()=>resolve(null)}};req.onerror=()=>resolve(null)}catch(_){resolve(null)}})}
  function studentData(){const data={escola:'Escola Professor Luiz',marcaDagua:'Cópia pessoal · Escola Professor Luiz',atualizadoEm:new Date().toISOString(),dados:{}};for(let i=0;i<localStorage.length;i++){const key=localStorage.key(i);if(key)data.dados[key]=localStorage.getItem(key)}return JSON.stringify(data,null,2)}
  function downloadCopy(){const link=document.createElement('a');link.href=URL.createObjectURL(new Blob([studentData()],{type:'application/json'}));link.download='Escola Professor Luiz - dados do aluno.json';link.click();setTimeout(()=>URL.revokeObjectURL(link.href),3000)}
  async function writeCopy(root,groups=['essencial'],progress=()=>{}){try{const folder=await root.getDirectoryHandle('Escola Professor Luiz - dados do aluno',{create:true});const file=await folder.getFileHandle('meu-progresso-e-historico.json',{create:true});const writer=await file.createWritable();await writer.write(studentData());await writer.close();const info=await folder.getFileHandle('LEIA-ME - Escola Professor Luiz.txt',{create:true});const infoWriter=await info.createWritable();await infoWriter.write('ESCOLA PROFESSOR LUIZ\n\nEsta pasta guarda o progresso e o histórico pessoal deste aluno.\nA cópia offline selecionada foi preparada no navegador para abrir mais rápido e funcionar sem internet após o download inicial.\n\nQuando houver internet, a escola continua recebendo atualizações automaticamente.\nCópia pessoal identificada: Escola Professor Luiz.');await infoWriter.close();if(groups.length){const cached=await prepareOffline(groups,progress);if(!cached)throw new Error('offline')}localStorage.setItem(BACKUP_READY,'1');return true}catch(_){return false}}
  /* A versao abaixo substitui a antiga: alem do historico, grava os arquivos marcados na pasta escolhida. */
  async function writeCopy(root,groups=['essencial'],progress=()=>{}){try{const folder=await root.getDirectoryHandle('Escola Professor Luiz - dados do aluno',{create:true});const file=await folder.getFileHandle('meu-progresso-e-historico.json',{create:true});const writer=await file.createWritable();await writer.write(studentData());await writer.close();const info=await folder.getFileHandle('LEIA-ME - Escola Professor Luiz.txt',{create:true});const infoWriter=await info.createWritable();await infoWriter.write('ESCOLA PROFESSOR LUIZ\n\nEsta pasta guarda o progresso e o historico pessoal deste aluno. Os itens escolhidos ficam na pasta Escola Professor Luiz - conteudo offline.');await infoWriter.close();if(groups.length){const copied=await copySelectedFiles(root,groups,progress);if(!copied.total||copied.failed===copied.total)throw new Error('copy');const cached=await prepareOffline(groups,()=>{});if(!cached)throw new Error('cache')}localStorage.setItem(BACKUP_READY,'1');return true}catch(_){return false}}
  async function automaticCopy(){const root=await db('get');if(!root||!root.queryPermission)return false;try{if(await root.queryPermission({mode:'readwrite'})!=='granted')return false;return await writeCopy(root,[])}catch(_){return false}}
  async function offerFolderUpdate(){
    if(localStorage.getItem(BACKUP_REVISION)===LOCAL_COPY_REVISION||document.getElementById('schoolLocalCopyUpdate'))return;
    const root=await db('get');
    if(!root||!root.queryPermission)return;
    try{if(await root.queryPermission({mode:'readwrite'})!=='granted')return}catch(_){return}
    const modal=document.createElement('div');modal.id='schoolLocalCopyUpdate';modal.className='school-local-copy-offer';
    modal.innerHTML='<section role="dialog" aria-modal="true" aria-label="Atualização da cópia local"><span>🔄</span><h2>Atualização disponível</h2><p>A Escola Professor Luiz recebeu novidades. Atualize a cópia da sua pasta para mantê-la pronta para estudo offline.</p><progress class="school-copy-progress" value="0" max="100" hidden></progress><p class="school-copy-status" aria-live="polite"></p><div><button class="school-copy-yes">Atualizar pasta agora</button><button class="school-copy-later">Agora não</button></div></section>';
    document.body.appendChild(modal);
    const status=modal.querySelector('.school-copy-status'),yes=modal.querySelector('.school-copy-yes'),progress=modal.querySelector('.school-copy-progress');
    modal.querySelector('.school-copy-later').onclick=()=>modal.remove();
    yes.onclick=async()=>{yes.disabled=true;progress.hidden=false;status.textContent='Atualizando a cópia local...';let groups=['essencial'];try{groups=JSON.parse(localStorage.getItem(BACKUP_GROUPS)||'["essencial"]')}catch(_){}const ok=await writeCopy(root,groups,data=>{const pct=data.total?Math.round(data.done/data.total*100):0;progress.value=pct;status.textContent='Atualizando: '+pct+'% ('+data.done+' de '+data.total+' arquivos)...'});if(ok){localStorage.setItem(BACKUP_REVISION,LOCAL_COPY_REVISION);modal.remove();alert('Cópia local atualizada com sucesso.')}else{yes.disabled=false;status.textContent='Não foi possível atualizar agora. Você poderá tentar novamente mais tarde.'}};
  }
  /* Atualiza a cópia ao trocar de página e periodicamente enquanto a escola está aberta. */
  window.addEventListener('pagehide',()=>{automaticCopy()});
  setInterval(()=>{automaticCopy()},120000);
  function offerLocalCopy(){
    const mobile=/Android|iPhone|iPad|iPod/i.test(navigator.userAgent);
    const canChooseFolder=!mobile&&typeof window.showDirectoryPicker==='function';
    /* Android e iPhone/iPad guardam a parte offline no próprio navegador.
       Não mostramos a escolha de pasta porque o sistema não permite que o site
       crie e mantenha uma pasta externa de forma confiável. */
    if(!canChooseFolder){
      if(!localStorage.getItem(BACKUP_READY))setTimeout(()=>prepareOffline(['essencial'],()=>{}).then(ok=>{if(ok)localStorage.setItem(BACKUP_READY,'1')}),1200);
      return;
    }
    if(localStorage.getItem(BACKUP_READY)||localStorage.getItem(BACKUP_DISMISSED)||document.getElementById('schoolLocalCopyOffer')){automaticCopy();offerFolderUpdate();return}
    const modal=document.createElement('div');modal.id='schoolLocalCopyOffer';modal.className='school-local-copy-offer';
    modal.innerHTML='<section role="dialog" aria-modal="true" aria-label="Pasta local e modo offline"><span>💾</span><h2>Ativar pasta pessoal e estudo offline?</h2><p>Com sua autorização, a escola prepara os itens escolhidos para abrir mais rápido e funcionar sem internet. No computador você também escolhe uma pasta pessoal.</p><div class="school-copy-choices"></div><p class="school-copy-space" aria-live="polite">Verificando espaço disponível…</p><progress class="school-copy-progress" value="0" max="100" hidden></progress><p class="school-copy-status" aria-live="polite"></p><button class="school-copy-terms" type="button">Ler detalhes importantes</button><p class="school-copy-details" hidden><b>No computador:</b> você escolhe uma pasta em Documentos, Arquivos ou cartão de memória e a escola grava a cópia nela. <b>No Android:</b> o navegador guarda o material no próprio aplicativo para uso offline; o Android não permite que um site crie ou descompacte automaticamente uma pasta externa. Baixe os pacotes ZIP abaixo, abra Arquivos ou Meus Arquivos, entre em Downloads, escolha Extrair e crie <b>Documentos/bkp_esc</b> ou use o cartão, se ele aparecer.</p><div class="school-copy-packages" hidden></div><div><button class="school-copy-yes">Preparar estudo offline</button><button class="school-copy-zip" type="button">Baixar pacotes ZIP</button><button class="school-copy-download" type="button">Baixar meu histórico</button><button class="school-copy-later">Agora não</button></div><label><input type="checkbox" class="school-copy-never"> Não perguntar novamente</label><small>Você poderá continuar usando a escola mesmo se não quiser preparar agora.</small></section>';
    document.body.appendChild(modal);
    const dialog=modal.querySelector('section');dialog.style.maxHeight='calc(100vh - 32px)';dialog.style.overflowY='auto';
    const choices=modal.querySelector('.school-copy-choices'),space=modal.querySelector('.school-copy-space'),status=modal.querySelector('.school-copy-status'),yesButton=modal.querySelector('.school-copy-yes');
    choices.innerHTML=Object.entries(OFFLINE_GROUPS).map(([key,item])=>'<label class="school-copy-choice"><input type="checkbox" value="'+key+'" '+(key==='essencial'?'checked':'')+'><span><b>'+item.nome+'</b><small>'+item.detalhe+'</small></span><em>~ '+item.mb.toLocaleString('pt-BR')+' MB</em></label>').join('');
    async function updateSpace(){const selected=[...choices.querySelectorAll('input:checked')].map(input=>input.value),needed=selected.reduce((sum,key)=>sum+OFFLINE_GROUPS[key].mb,0),info=await storageInfo();if(!selected.length){space.textContent='Escolha pelo menos um item para copiar.';yesButton.disabled=true;return}yesButton.disabled=false;if(!info){space.textContent='Itens selecionados: cerca de '+needed.toLocaleString('pt-BR')+' MB. O navegador não informou o espaço livre.';return}const free=mb(info.livre);if(needed>free){space.innerHTML='<b>Espaço insuficiente.</b> Itens marcados: cerca de '+needed.toLocaleString('pt-BR')+' MB · espaço livre informado: '+free.toLocaleString('pt-BR')+' MB.';yesButton.disabled=true}else space.textContent='Itens marcados: cerca de '+needed.toLocaleString('pt-BR')+' MB · espaço livre informado: '+free.toLocaleString('pt-BR')+' MB.'}
    choices.addEventListener('change',updateSpace);updateSpace();
    modal.querySelector('.school-copy-terms').onclick=()=>{const details=modal.querySelector('.school-copy-details');details.hidden=!details.hidden};
    modal.querySelector('.school-copy-later').onclick=()=>{if(modal.querySelector('.school-copy-never').checked)localStorage.setItem(BACKUP_DISMISSED,'1');modal.remove()};
    modal.querySelector('.school-copy-download').onclick=()=>{downloadCopy();status.textContent='O arquivo do seu histórico foi enviado para os Downloads. Escolha Arquivos ou Documentos no aviso do aparelho, quando ele aparecer.'};
    modal.querySelector('.school-copy-zip').onclick=()=>{const groups=[...choices.querySelectorAll('input:checked')].map(input=>input.value),box=modal.querySelector('.school-copy-packages');if(!groups.length){status.textContent='Escolha pelo menos um item antes de baixar.';return}box.hidden=false;box.style.cssText='display:flex;flex-direction:column;align-items:stretch;gap:8px;margin:14px 0;padding:12px;border:1px solid #bdd8cd;border-radius:14px;background:#edf6f1;text-align:left';box.innerHTML='<b>Pacotes prontos para baixar</b><small>No Android: depois abra Arquivos > Downloads > ZIP > Extrair > Documentos/bkp_esc ou cartão de memória.</small>'+groups.map(key=>{const pack=DOWNLOAD_PACKAGES[key],url=new URL('downloads/'+pack.file,appRoot).href;return '<a style="display:flex;justify-content:space-between;gap:10px;padding:10px 12px;border-radius:9px;background:#126050;color:#fff;text-decoration:none;font-weight:800" href="'+url+'" download>'+pack.label+' <em style="font-style:normal;white-space:nowrap;color:#ffe29a">'+pack.size+'</em> ↓</a>'}).join('');status.textContent='Toque em cada pacote que deseja baixar. O navegador ou o Android perguntará onde salvar, quando esse recurso estiver disponível.';};
    modal.querySelector('.school-copy-yes').onclick=async()=>{
      const groups=[...choices.querySelectorAll('input:checked')].map(input=>input.value),yes=modal.querySelector('.school-copy-yes'),needed=groups.reduce((sum,key)=>sum+OFFLINE_GROUPS[key].mb,0);
      const mobile=/Android|iPhone|iPad|iPod/i.test(navigator.userAgent);
      /* No Android a pasta externa e controlada pelo sistema. A escola usa o cache
         do navegador, sem abrir uma escolha de pasta que pode ficar bloqueada. */
      if(mobile||!window.showDirectoryPicker){
        yes.disabled=true;yes.textContent='Preparando no navegador...';
        const progress=modal.querySelector('.school-copy-progress');progress.hidden=false;progress.value=0;
        status.textContent='Aguarde: baixando os itens selecionados para uso offline neste navegador...';
        const ready=await prepareOffline(groups,data=>{const percent=data.total?Math.round(data.done/data.total*100):0;progress.value=percent;status.textContent='Preparando para uso offline: '+percent+'% ('+data.done+' de '+data.total+' arquivos)...'});
        if(ready){localStorage.setItem(BACKUP_READY,'1');modal.remove();alert('Pronto! Os itens escolhidos foram preparados para funcionar offline neste navegador. Para guardar somente seu histórico em Arquivos, use “Baixar meu histórico”.')}else{yes.disabled=false;yes.textContent='Tentar preparar novamente';status.innerHTML='<b>Não foi possível concluir agora.</b> A escola continua normal pela internet. Você pode tentar de novo mais tarde ou seguir sem preparar a cópia.'}
        return;
      }
      yes.disabled=true;yes.textContent='Abrindo escolha de pasta...';
      try{
        if(!window.showDirectoryPicker)throw new Error('sem pasta');
        /* Precisa ser a primeira acao assincrona: tablets bloqueiam a janela se houver uma espera antes dela. */
        const root=await window.showDirectoryPicker({mode:'readwrite'});
        const info=await storageInfo();if(info&&needed>mb(info.livre)){yes.disabled=false;yes.textContent='Ativar pasta e copiar itens marcados';status.textContent='Espaco insuficiente para os itens marcados. Escolha menos itens e tente de novo.';return}
        status.textContent='Aguarde: preparando a cópia no aparelho…';modal.querySelector('.school-copy-progress').hidden=false;
        if(!await writeCopy(root,groups,data=>{const percent=data.total?Math.round(data.done/data.total*100):0;modal.querySelector('.school-copy-progress').value=percent;status.textContent='Copiando: '+percent+'% ('+data.done+' de '+data.total+' arquivos)…'}))throw new Error('falhou');
        await db('put',root);localStorage.setItem(BACKUP_GROUPS,JSON.stringify(groups));localStorage.setItem(BACKUP_REVISION,LOCAL_COPY_REVISION);modal.remove();
        alert('Pronto! Sua pasta pessoal e os itens selecionados foram preparados para estudo offline.');
      }catch(_){yes.disabled=false;yes.textContent='Tentar escolher uma pasta novamente';status.innerHTML='<b>A pasta não foi escolhida.</b> Nada foi copiado. Tente novamente ou use “Baixar meu histórico” para guardar apenas seu progresso.';}
    };
  }
  function mount(){
    if(document.getElementById('laranjinhaLauncher'))return;
    const launch=document.createElement('button'); launch.id='laranjinhaLauncher'; launch.className='laranjinha-launcher'; launch.title='Acordar e conversar com Laranjinha'; launch.setAttribute('aria-label','Acordar Laranjinha'); launch.innerHTML='<img src="assets/laranjinha-gatinho-cesta.png" alt="Laranjinha dormindo em sua cesta">';
    const panel=document.createElement('aside'); panel.id='laranjinhaPanel'; panel.className='laranjinha-panel'; panel.setAttribute('aria-label','Laranjinha, assistente de música');
    panel.innerHTML='<div class="laranjinha-head"><div class="laranjinha-cat"><img src="assets/laranjinha-gatinho-cesta.png" alt="Laranjinha acordado em sua cesta"></div><div><b>Laranjinha</b><small>Assistente de música de toda a escola</small></div><button class="laranjinha-close" title="Fazer Laranjinha sair">Sair ×</button></div><div class="laranjinha-log" aria-live="polite"></div><div class="laranjinha-actions"><button data-l="course">🔎 Procurar na escola</button><button data-l="web" class="secondary">🌐 Ampliar na internet</button><button data-l="folder" class="secondary">💾 Salvar no aparelho</button><button data-l="import" class="secondary">📂 Restaurar cópia</button></div><p class="laranjinha-tip">Escreva ou fale. Primeiro procuro em toda a Escola Professor Luiz; depois você pode ampliar na internet.</p><div class="laranjinha-compose"><input maxlength="360" placeholder="Pergunte sobre música..." aria-label="Pergunta ao Laranjinha"><button class="laranjinha-mic" title="Falar com Laranjinha" aria-label="Falar com Laranjinha">🎙</button><button class="laranjinha-send">Enviar</button></div>';
    document.body.append(launch,panel);
    /* Painel maior, ajustável e com escolha entre voz e conversa escrita. */
    const oldInput=panel.querySelector('.laranjinha-compose input');
    const questionBox=document.createElement('textarea');
    questionBox.maxLength=600;
    questionBox.placeholder='Ex.: O que é nota musical e como usar no violão?';
    questionBox.setAttribute('aria-label','Pergunta ao Laranjinha');
    oldInput.replaceWith(questionBox);
    const head=panel.querySelector('.laranjinha-head');
    const voiceControl=document.createElement('button');
    voiceControl.type='button';voiceControl.className='laranjinha-voice';
    const minimizeControl=document.createElement('button');
    minimizeControl.type='button';minimizeControl.className='laranjinha-minimize';minimizeControl.textContent='−';minimizeControl.title='Diminuir conversa';
    head.insertBefore(voiceControl,head.querySelector('.laranjinha-close'));
    head.insertBefore(minimizeControl,head.querySelector('.laranjinha-close'));
    panel.querySelector('[data-l="course"]').textContent='🔎 Pesquisar e explicar';
    panel.querySelector('.laranjinha-tip').textContent='Escreva ou fale um tema: explico o que é, para que serve, como e onde usar. Arraste a borda inferior direita para ajustar a conversa.';
    const sizeControls=document.createElement('div');
    sizeControls.className='laranjinha-size-controls';
    sizeControls.title='Ajustar tamanho do Laranjinha';
    sizeControls.innerHTML='<span>Laranjinha · ajustes</span><button type="button" data-size="smaller" aria-label="Diminuir Laranjinha">−</button><button type="button" data-size="larger" aria-label="Aumentar Laranjinha">+</button>';
    document.body.appendChild(sizeControls);
    const catImage=new URL('assets/laranjinha-gatinho-cesta.png',appRoot).href;
    launch.querySelector('img').src=catImage;
    panel.querySelector('.laranjinha-cat img').src=catImage;
    if('serviceWorker'in navigator)navigator.serviceWorker.register(new URL('offline.js',appRoot)).catch(()=>{});
    offerLocalCopy();
    function changeSize(amount){
      const current=Math.round(launch.getBoundingClientRect().width);
      const size=Math.max(56,Math.min(280,current+amount));
      launch.style.setProperty('width',size+'px','important');
      launch.style.setProperty('height',size+'px','important');
      try{localStorage.setItem(SIZE_KEY,String(size))}catch(_){}
    }
    try{const savedSize=Number(localStorage.getItem(SIZE_KEY)||0);if(savedSize)changeSize(savedSize-Math.round(launch.getBoundingClientRect().width))}catch(_){}
    sizeControls.querySelector('[data-size="smaller"]').onclick=event=>{event.preventDefault();event.stopPropagation();changeSize(-16)};
    sizeControls.querySelector('[data-size="larger"]').onclick=event=>{event.preventDefault();event.stopPropagation();changeSize(16)};
    /* O botão pode ser arrastado para qualquer canto e a posição fica salva neste aparelho. */
    try{
      const saved=JSON.parse(localStorage.getItem(POSITION_KEY)||'null');
      if(Number.isFinite(saved?.x)&&Number.isFinite(saved?.y)){
        launch.style.left=saved.x+'px'; launch.style.top=saved.y+'px';
        launch.style.right='auto'; launch.style.bottom='auto';
      }
    }catch(_){}
    let dragging=null,justDragged=false;
    launch.addEventListener('pointerdown',event=>{
      if(event.button!==undefined&&event.button!==0)return;
      const box=launch.getBoundingClientRect();
      dragging={dx:event.clientX-box.left,dy:event.clientY-box.top,moved:false};
      launch.setPointerCapture?.(event.pointerId);
      event.preventDefault();
    });
    launch.addEventListener('pointermove',event=>{
      if(!dragging)return;
      const x=Math.max(4,Math.min(window.innerWidth-launch.offsetWidth-4,event.clientX-dragging.dx));
      const y=Math.max(4,Math.min(window.innerHeight-launch.offsetHeight-4,event.clientY-dragging.dy));
      const old=launch.getBoundingClientRect();
      if(Math.abs(x-old.left)>3||Math.abs(y-old.top)>3)dragging.moved=true;
      launch.style.left=x+'px'; launch.style.top=y+'px';
      launch.style.right='auto'; launch.style.bottom='auto';
    });
    const finishDrag=event=>{
      if(!dragging)return;
      justDragged=dragging.moved;
      const box=launch.getBoundingClientRect();
      localStorage.setItem(POSITION_KEY,JSON.stringify({x:Math.round(box.left),y:Math.round(box.top)}));
      dragging=null;
      launch.releasePointerCapture?.(event.pointerId);
    };
    launch.addEventListener('pointerup',finishDrag);
    launch.addEventListener('pointercancel',finishDrag);
    launch.addEventListener('click',event=>{
      if(!justDragged)return;
      justDragged=false; event.preventDefault(); event.stopImmediatePropagation();
    },true);
    const log=panel.querySelector('.laranjinha-log'), input=panel.querySelector('textarea');
    let voiceActive=localStorage.getItem(VOICE_KEY)!=='off';
    function updateVoice(){voiceControl.textContent=voiceActive?'🔊 Voz':'🔇 Só chat';voiceControl.title=voiceActive?'Desligar voz: continuar somente por conversa escrita':'Ligar a voz do Laranjinha';voiceControl.setAttribute('aria-pressed',String(voiceActive))}
    updateVoice();
    /* Toda fala respeita a escolha "Só chat", inclusive mensagens automáticas. */
    const spokenSay=say;
    say=(text,who='bot',voice=false)=>spokenSay(text,who,voice&&voiceActive);
    voiceControl.onclick=()=>{voiceActive=!voiceActive;localStorage.setItem(VOICE_KEY,voiceActive?'on':'off');if(!voiceActive&&'speechSynthesis'in window)speechSynthesis.cancel();updateVoice()};
    minimizeControl.onclick=()=>{panel.classList.toggle('compact');minimizeControl.textContent=panel.classList.contains('compact')?'□':'−';minimizeControl.title=panel.classList.contains('compact')?'Abrir conversa':'Diminuir conversa'};
    function say(text,who='bot',voice=false){const bubble=document.createElement('div');bubble.className='laranjinha-msg '+who;bubble.textContent=text;log.appendChild(bubble);log.scrollTop=log.scrollHeight;if(voice&&'speechSynthesis'in window){speechSynthesis.cancel();const utterance=new SpeechSynthesisUtterance(text);utterance.lang='pt-BR';utterance.rate=1.05;utterance.pitch=1.15;speechSynthesis.speak(utterance)}}
    function answer(value){const question=clean(value);if(!question)return;say(question,'user');const hit=findInSchool(question);const reply=hit?'Encontrei esta informação na Escola Professor Luiz:\n\n'+hit+'\n\nPosso explicar com palavras mais simples ou você pode ampliar na internet.':'Ainda não encontrei uma resposta clara no material da escola. Use “Ampliar na internet” para pesquisar outras fontes ou guarde esta dúvida para estudar depois.';memoria.push({pergunta:question,resposta:reply,data:new Date().toISOString(),pagina:document.title});save();say(reply,'bot',true)}
    async function backup(){const data=JSON.stringify({nome:'Conhecimentos do Laranjinha',criadoEm:new Date().toISOString(),conhecimentos:memoria},null,2);try{if(!window.showDirectoryPicker)throw new Error('sem pasta');const root=await window.showDirectoryPicker({mode:'readwrite'});const folder=await root.getDirectoryHandle('Conhecimentos do Laranjinha',{create:true});const file=await folder.getFileHandle('conhecimentos-laranjinha.json',{create:true});const write=await file.createWritable();await write.write(data);await write.close();say('Pronto! Criei a pasta “Conhecimentos do Laranjinha” no local escolhido e salvei sua cópia.','bot',true)}catch(_){const link=document.createElement('a');link.href=URL.createObjectURL(new Blob([data],{type:'application/json'}));link.download='Conhecimentos do Laranjinha - copia.json';link.click();URL.revokeObjectURL(link.href);say('Este navegador não permite criar uma pasta diretamente. Baixei a cópia: salve-a em Documentos ou Arquivos, numa pasta chamada “Conhecimentos do Laranjinha”.','bot',true)}}
    function restore(){const file=document.createElement('input');file.type='file';file.accept='application/json';file.onchange=async()=>{try{const raw=JSON.parse(await file.files[0].text());memoria=Array.isArray(raw.conhecimentos)?raw.conhecimentos:[];save();say('Cópia restaurada. Encontrei '+memoria.length+' conhecimento(s) guardado(s).','bot',true)}catch(_){say('Não consegui ler esta cópia. Escolha um arquivo de conhecimentos do Laranjinha.','bot',true)}};file.click()}
    function web(){const question=input.value.trim()||'violão música teoria musical';say('Vou abrir uma pesquisa externa. Confira as fontes: páginas externas podem mudar e não pertencem à escola.','bot');window.open('https://www.google.com/search?q='+encodeURIComponent(question),'_blank','noopener,noreferrer')}
    function speech(){const Recognition=window.SpeechRecognition||window.webkitSpeechRecognition;if(!Recognition){say('Seu navegador não oferece fala por aqui. Escreva a pergunta que eu respondo.','bot',true);return}const recognizer=new Recognition();recognizer.lang='pt-BR';recognizer.interimResults=false;recognizer.maxAlternatives=1;recognizer.onresult=event=>{input.value=event.results[0][0].transcript;answer(input.value);input.value=''};recognizer.onerror=()=>say('Não consegui ouvir agora. Tente novamente ou escreva sua pergunta.','bot');recognizer.start()}
    launch.onclick=()=>{launch.classList.add('is-awake');setTimeout(()=>launch.classList.remove('is-awake'),750);panel.classList.add('open');launch.setAttribute('aria-expanded','true');if(!log.children.length)say('Olá! Eu sou o Laranjinha. Acordei para ajudar. Procuro primeiro em toda a Escola Professor Luiz. Posso ajudar com violão, partitura, cifras, tablatura, ritmo e teoria.','bot',true)};
    panel.querySelector('.laranjinha-close').onclick=()=>{panel.classList.remove('open');launch.setAttribute('aria-expanded','false');if('speechSynthesis'in window)speechSynthesis.cancel()};
    panel.querySelector('.laranjinha-send').onclick=()=>{answer(input.value);input.value=''}; input.onkeydown=event=>{if(event.key==='Enter'){answer(input.value);input.value=''}};
    panel.querySelector('.laranjinha-mic').onclick=speech; panel.querySelector('[data-l="course"]').onclick=()=>{if(input.value.trim())answer(input.value);else say('Escreva uma pergunta, por exemplo: “o que é uma pestana?”','bot')}; panel.querySelector('[data-l="web"]').onclick=web; panel.querySelector('[data-l="folder"]').onclick=backup; panel.querySelector('[data-l="import"]').onclick=restore;
    /* Resposta didática: não apenas localiza uma frase; explica o assunto ao aluno. */
    const askDetailed=value=>{
      const question=clean(value);if(!question)return;
      say(question,'user');
      const reply=explainInSchool(question);
      memoria.push({pergunta:question,resposta:reply,data:new Date().toISOString(),pagina:document.title});save();
      if(voiceActive&&'speechSynthesis'in window){
        const utterance=new SpeechSynthesisUtterance(reply);utterance.lang='pt-BR';utterance.rate=1.05;utterance.pitch=1.15;speechSynthesis.cancel();speechSynthesis.speak(utterance);
      }
      const bubble=document.createElement('div');bubble.className='laranjinha-msg bot';bubble.textContent=reply;log.appendChild(bubble);log.scrollTop=log.scrollHeight;
    };
    panel.querySelector('.laranjinha-send').onclick=()=>{askDetailed(input.value);input.value=''};
    input.onkeydown=event=>{if(event.key==='Enter'&&!event.shiftKey){event.preventDefault();askDetailed(input.value);input.value=''}};
    panel.querySelector('[data-l="course"]').onclick=()=>{if(input.value.trim())askDetailed(input.value);else say('Escreva um assunto, por exemplo: “o que é uma nota musical?”','bot')};
    panel.querySelector('.laranjinha-mic').onclick=()=>{
      const Recognition=window.SpeechRecognition||window.webkitSpeechRecognition;
      if(!Recognition){say('Seu navegador não oferece fala por aqui. Escreva a pergunta que eu respondo.','bot');return}
      const recognizer=new Recognition();recognizer.lang='pt-BR';recognizer.interimResults=false;recognizer.maxAlternatives=1;
      recognizer.onresult=event=>{input.value=event.results[0][0].transcript;askDetailed(input.value);input.value=''};
      recognizer.onerror=()=>say('Não consegui ouvir agora. Tente novamente ou escreva sua pergunta.','bot');recognizer.start();
    };
  }
  if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',mount);else mount();
})();
