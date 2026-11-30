(() => {
  const defaults = [
    { name: 'Sol', freq: 392, y: 145, tab: '3ª · casa 0' },
    { name: 'Lá', freq: 440, y: 135, tab: '3ª · casa 2' },
    { name: 'Si', freq: 493.88, y: 125, tab: '2ª · casa 0' },
    { name: 'Dó', freq: 523.25, y: 115, tab: '2ª · casa 1' }
  ];
  const positions = [255, 430, 605, 780];
  const noteNames = { C: 'Dó', D: 'Ré', E: 'Mi', F: 'Fá', G: 'Sol', A: 'Lá', B: 'Si' };
  const semitones = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };
  const $ = id => document.getElementById(id);
  const groups = [...document.querySelectorAll('[data-note]')];
  const beats = [...document.querySelectorAll('.beat-row span')];
  const bpm = $('bpm'), student = $('studentNotes'), instrument = $('instrument');
  const metroMode = $('metroMode'), metroVolume = $('metroVolume'), status = $('status');
  const card = $('metronomeCard'), importInfo = $('importInfo'), scoreFile = $('scoreFile');
  let audio = null, running = false, timers = [], segments = [defaults.map(note => ({ ...note }))], segmentIndex = 0;
  let scoreTitle = 'Exercício inicial', meter = '4/4', libraryItems = [];

  const currentNotes = () => segments[segmentIndex] || [];
  function ctx() { audio ||= new (window.AudioContext || window.webkitAudioContext)(); if (audio.state === 'suspended') audio.resume(); return audio; }
  function clearTimers() { timers.forEach(clearTimeout); timers = []; }
  function later(fn, ms) { timers.push(setTimeout(fn, ms)); }

  function setMetro() {
    const on = metroMode.value !== 'off';
    card.hidden = !on;
    card.classList.toggle('running', running && on);
    card.style.setProperty('--beat-duration', `${60000 / Number(bpm.value)}ms`);
    $('metroLabel').textContent = `${{ sound: 'som e imagem', visual: 'somente imagem', off: 'desligado' }[metroMode.value]} · ${bpm.value} BPM`;
    $('metroVolumeValue').textContent = `${metroVolume.value}%`;
    $('bpmValue').textContent = `${bpm.value} BPM`;
  }
  function audioTone(at, freq, duration, accent = false) {
    const c = ctx(), oscillator = c.createOscillator(), gain = c.createGain();
    const kind = instrument.value;
    oscillator.type = kind === 'piano' ? 'sine' : kind === 'flute' ? 'triangle' : 'triangle';
    oscillator.frequency.setValueAtTime(freq, at);
    const volume = kind === 'guitar' ? .16 : .12;
    gain.gain.setValueAtTime(accent ? volume * 1.25 : volume, at);
    gain.gain.exponentialRampToValueAtTime(.001, at + duration * .85);
    oscillator.connect(gain).connect(c.destination); oscillator.start(at); oscillator.stop(at + duration);
  }
  function metronomeTone(at, accent) {
    const c = ctx(), oscillator = c.createOscillator(), gain = c.createGain();
    oscillator.type = 'square'; oscillator.frequency.setValueAtTime(accent ? 1220 : 820, at);
    gain.gain.setValueAtTime(Number(metroVolume.value) / 100 * .16, at);
    gain.gain.exponentialRampToValueAtTime(.001, at + .06);
    oscillator.connect(gain).connect(c.destination); oscillator.start(at); oscillator.stop(at + .07);
  }
  function clear() { groups.forEach(group => group.classList.remove('active', 'done')); beats.forEach(beat => beat.classList.remove('active')); status.classList.remove('good'); }
  function stop(message = 'Exercício parado.') { running = false; clearTimers(); card.classList.remove('running'); $('start').disabled = false; $('demo').disabled = false; $('stop').disabled = true; if (message) status.textContent = message; }

  function updateSegmentControls() {
    $('previousSegment').disabled = segmentIndex === 0;
    $('nextSegment').disabled = segmentIndex >= segments.length - 1;
    $('measureLabel').textContent = segments.length > 1
      ? `${scoreTitle.toUpperCase()} · TRECHO ${segmentIndex + 1} DE ${segments.length} · ${meter}`
      : `COMPASSO 1 · ${meter}`;
  }
  function redrawScore() {
    const notes = currentNotes();
    groups.forEach((group, index) => {
      const note = notes[index]; group.hidden = !note;
      if (!note) return;
      group.setAttribute('transform', `translate(${positions[index]} ${note.y})`);
      const texts = group.querySelectorAll('text'); texts[0].textContent = note.name; texts[1].textContent = note.tab || 'posição a definir';
    });
    beats.forEach((beat, index) => { beat.hidden = index >= notes.length; beat.textContent = index + 1; });
    updateSegmentControls();
  }
  function setSegment(index) {
    stop(''); segmentIndex = Math.max(0, Math.min(index, segments.length - 1)); clear(); redrawScore();
    status.textContent = `Trecho ${segmentIndex + 1} de ${segments.length} pronto. Escolha quantas notas você toca e comece.`;
  }

  function play(demo) {
    const notes = currentNotes(); if (!notes.length) return;
    stop(''); clear(); running = true; $('start').disabled = true; $('demo').disabled = true; $('stop').disabled = false; setMetro();
    const mine = Math.min(Number(student.value), notes.length), beat = 60000 / Number(bpm.value), begin = ctx().currentTime + .08;
    status.textContent = demo ? 'Demonstração em andamento: acompanhe a partitura.' : `Sua vez: toque ${mine === 1 ? 'a primeira nota' : `as ${mine} primeiras notas`}; o sistema completa as demais.`;
    notes.forEach((note, index) => {
      const time = beat * index;
      if (metroMode.value === 'sound') metronomeTone(begin + time / 1000, index === 0);
      if (demo || index >= mine) audioTone(begin + time / 1000, note.freq, beat / 1000, index === 0);
      later(() => { if (running && groups[index]) { groups[index].classList.add('active'); beats[index].classList.add('active'); } }, time);
      later(() => { if (groups[index]) { groups[index].classList.remove('active'); groups[index].classList.add('done'); beats[index].classList.remove('active'); } }, time + beat - 35);
    });
    later(() => { if (!running) return; running = false; card.classList.remove('running'); $('start').disabled = false; $('demo').disabled = false; $('stop').disabled = true; status.textContent = segmentIndex < segments.length - 1 ? '✓ Trecho concluído! Abra o próximo trecho para continuar a partitura.' : '✓ Partitura concluída! Repita um trecho ou comece novamente.'; status.classList.add('good'); }, beat * notes.length + 50);
  }

  function frequency(step, alter, octave) { const midi = (Number(octave) + 1) * 12 + semitones[step] + Number(alter || 0); return 440 * Math.pow(2, (midi - 69) / 12); }
  function visualY(step, alter, octave) { const midi = (Number(octave) + 1) * 12 + semitones[step] + Number(alter || 0); return Math.max(90, Math.min(160, 145 - (midi - 67) * 5)); }
  function notesFromMeasure(measure) {
    return [...measure.querySelectorAll(':scope > note')].filter(note => !note.querySelector('rest') && !note.querySelector('chord')).map(note => {
      const step = note.querySelector('pitch > step')?.textContent?.trim(); const octave = note.querySelector('pitch > octave')?.textContent;
      const alter = note.querySelector('pitch > alter')?.textContent || 0; if (!step || octave === undefined) return null;
      const signal = Number(alter) === 1 ? '♯' : Number(alter) === -1 ? '♭' : '';
      return { name: `${noteNames[step] || step}${signal}`, freq: frequency(step, alter, octave), y: visualY(step, alter, octave), tab: 'posição a definir' };
    }).filter(Boolean);
  }
  function parseMusicXml(text, fileName) {
    const xml = new DOMParser().parseFromString(text, 'application/xml'); if (xml.querySelector('parsererror')) throw new Error('arquivo não é MusicXML válido');
    const beatsValue = xml.querySelector('part > measure > attributes > time > beats')?.textContent?.trim();
    const beatType = xml.querySelector('part > measure > attributes > time > beat-type')?.textContent?.trim(); meter = beatsValue && beatType ? `${beatsValue}/${beatType}` : '4/4';
    const measures = [...xml.querySelectorAll('part > measure')].map(notesFromMeasure).filter(group => group.length);
    if (!measures.length) throw new Error('nenhuma nota tocável foi encontrada');
    segments = measures.flatMap(group => { const chunks = []; for (let i = 0; i < group.length; i += 4) chunks.push(group.slice(i, i + 4)); return chunks; });
    scoreTitle = fileName.replace(/\.(musicxml|xml|mxl)$/i, '').replace(/[-_]+/g, ' ').trim() || 'Partitura importada'; segmentIndex = 0;
    redrawScore(); clear(); importInfo.textContent = `✓ “${scoreTitle}” foi aberta. São ${segments.length} trecho(s) de prática; avance em “Próximo trecho” até concluir a música.`; status.textContent = 'Partitura carregada. Comece pelo trecho 1.';
  }
  async function parseMxl(buffer, fileName) { if (!window.fflate) throw new Error('leitor MXL não foi carregado'); const files = window.fflate.unzipSync(new Uint8Array(buffer)); const xmlName = Object.keys(files).find(item => /(^|\/)[^/]+\.(musicxml|xml)$/i.test(item) && !/META-INF/i.test(item)); if (!xmlName) throw new Error('não há MusicXML dentro deste MXL'); parseMusicXml(window.fflate.strFromU8(files[xmlName]), fileName); }
  async function openFile(file) {
    if (!file) return; const name = file.name.toLowerCase();
    try { if (name.endsWith('.xml') || name.endsWith('.musicxml')) parseMusicXml(await file.text(), file.name); else if (name.endsWith('.mxl')) await parseMxl(await file.arrayBuffer(), file.name); else throw new Error('escolha um arquivo MusicXML (.musicxml, .xml ou .mxl)'); }
    catch (error) { importInfo.textContent = `Não foi possível abrir “${file.name}”: ${error.message}.`; }
  }
  async function loadLibrary() {
    const picker = $('libraryPicker'); picker.hidden = !picker.hidden; if (picker.hidden || libraryItems.length) return;
    try { const data = await fetch('../repertorio-publico/index.json', { cache: 'no-store' }).then(response => { if (!response.ok) throw new Error('índice indisponível'); return response.json(); }); libraryItems = data.items || []; const select = $('libraryScores'); select.innerHTML = libraryItems.map((item, index) => `<option value="${index}">${item.title} — ${item.author || 'Autor desconhecido'}</option>`).join(''); }
    catch (error) { $('libraryScores').innerHTML = '<option>Não foi possível carregar a biblioteca agora.</option>'; importInfo.textContent = `Biblioteca indisponível: ${error.message}. Você ainda pode importar um MusicXML externo.`; }
  }
  async function loadLibraryScore() {
    const item = libraryItems[Number($('libraryScores').value)]; if (!item?.playUrl) return;
    importInfo.textContent = `Abrindo “${item.title}”…`;
    try { const response = await fetch(item.playUrl); if (!response.ok) throw new Error('arquivo não encontrado'); const buffer = await response.arrayBuffer(); if (/\.mxl$/i.test(item.playUrl)) await parseMxl(buffer, item.title); else parseMusicXml(new TextDecoder().decode(buffer), item.title); $('libraryPicker').hidden = true; }
    catch (error) { importInfo.textContent = `Não foi possível abrir “${item.title}”: ${error.message}.`; }
  }

  bpm.addEventListener('input', setMetro); metroMode.addEventListener('change', setMetro); metroVolume.addEventListener('input', setMetro);
  $('demo').addEventListener('click', () => play(true)); $('start').addEventListener('click', () => play(false)); $('stop').addEventListener('click', () => stop());
  $('previousSegment').addEventListener('click', () => setSegment(segmentIndex - 1)); $('nextSegment').addEventListener('click', () => setSegment(segmentIndex + 1));
  student.addEventListener('change', () => { clear(); status.textContent = 'Configuração atualizada. Clique em “Começar compasso”.'; });
  $('openLibrary').addEventListener('click', loadLibrary); $('closeLibrary').addEventListener('click', () => { $('libraryPicker').hidden = true; }); $('loadLibraryScore').addEventListener('click', loadLibraryScore); scoreFile.addEventListener('change', event => openFile(event.target.files[0]));
  redrawScore(); setMetro();
})();
