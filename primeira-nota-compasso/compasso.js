(() => {
  const defaults = [
    { name: 'Sol', freq: 392, y: 145, tab: '3ª · casa 0' },
    { name: 'Lá', freq: 440, y: 135, tab: '3ª · casa 2' },
    { name: 'Si', freq: 493.88, y: 125, tab: '2ª · casa 0' },
    { name: 'Dó', freq: 523.25, y: 115, tab: '2ª · casa 1' }
  ];
  let notes = defaults.map(note => ({ ...note }));
  const positions = [255, 430, 605, 780];
  const noteNames = { C: 'Dó', D: 'Ré', E: 'Mi', F: 'Fá', G: 'Sol', A: 'Lá', B: 'Si' };
  const semitones = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };
  const $ = id => document.getElementById(id);
  const groups = [...document.querySelectorAll('[data-note]')];
  const beats = [...document.querySelectorAll('.beat-row span')];
  const bpm = $('bpm'), student = $('studentNotes'), instrument = $('instrument');
  const metroMode = $('metroMode'), metroVolume = $('metroVolume'), status = $('status');
  const card = $('metronomeCard'), importInfo = $('importInfo'), scoreFile = $('scoreFile');
  let audio = null, running = false, timers = [];

  function ctx() {
    audio ||= new (window.AudioContext || window.webkitAudioContext)();
    if (audio.state === 'suspended') audio.resume();
    return audio;
  }

  function clearTimers() { timers.forEach(clearTimeout); timers = []; }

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
    oscillator.connect(gain).connect(c.destination);
    oscillator.start(at);
    oscillator.stop(at + duration);
  }

  function metronomeTone(at, accent) {
    const c = ctx(), oscillator = c.createOscillator(), gain = c.createGain();
    oscillator.type = 'square';
    oscillator.frequency.setValueAtTime(accent ? 1220 : 820, at);
    gain.gain.setValueAtTime(Number(metroVolume.value) / 100 * .16, at);
    gain.gain.exponentialRampToValueAtTime(.001, at + .06);
    oscillator.connect(gain).connect(c.destination);
    oscillator.start(at);
    oscillator.stop(at + .07);
  }

  function clear() {
    groups.forEach(group => group.classList.remove('active', 'done'));
    beats.forEach(beat => beat.classList.remove('active'));
    status.classList.remove('good');
  }

  function stop(message = 'Exercício parado.') {
    running = false;
    clearTimers();
    card.classList.remove('running');
    $('start').disabled = false;
    $('demo').disabled = false;
    $('stop').disabled = true;
    if (message) status.textContent = message;
  }

  function later(fn, ms) { timers.push(setTimeout(fn, ms)); }

  function redrawScore() {
    groups.forEach((group, index) => {
      const note = notes[index];
      group.hidden = !note;
      if (!note) return;
      group.setAttribute('transform', `translate(${positions[index]} ${note.y})`);
      const texts = group.querySelectorAll('text');
      texts[0].textContent = note.name;
      texts[1].textContent = note.tab || 'posição a definir';
    });
    beats.forEach((beat, index) => { beat.hidden = index >= notes.length; });
  }

  function play(demo) {
    stop(''); clear(); running = true;
    $('start').disabled = true; $('demo').disabled = true; $('stop').disabled = false;
    setMetro();
    const mine = Math.min(Number(student.value), notes.length);
    const beat = 60000 / Number(bpm.value), begin = ctx().currentTime + .08;
    status.textContent = demo
      ? 'Demonstração em andamento: acompanhe a partitura.'
      : `Sua vez: toque ${mine === 1 ? 'a primeira nota' : `as ${mine} primeiras notas`}; o sistema completa o restante.`;
    notes.forEach((note, index) => {
      const time = beat * index;
      if (metroMode.value === 'sound') metronomeTone(begin + time / 1000, index === 0);
      if (demo || index >= mine) audioTone(begin + time / 1000, note.freq, beat / 1000, index === 0);
      later(() => { if (running) { groups[index].classList.add('active'); beats[index].classList.add('active'); } }, time);
      later(() => { groups[index].classList.remove('active'); groups[index].classList.add('done'); beats[index].classList.remove('active'); }, time + beat - 35);
    });
    later(() => {
      if (!running) return;
      running = false; card.classList.remove('running');
      $('start').disabled = false; $('demo').disabled = false; $('stop').disabled = true;
      status.textContent = '✓ Compasso concluído! Repita e aumente a quantidade de notas que você toca.';
      status.classList.add('good');
    }, beat * notes.length + 50);
  }

  function frequency(step, alter, octave) {
    const midi = (Number(octave) + 1) * 12 + semitones[step] + Number(alter || 0);
    return 440 * Math.pow(2, (midi - 69) / 12);
  }

  function parseMusicXml(text, fileName) {
    const xml = new DOMParser().parseFromString(text, 'application/xml');
    if (xml.querySelector('parsererror')) throw new Error('arquivo não é MusicXML válido');
    const read = [...xml.querySelectorAll('part > measure > note')]
      .filter(note => !note.querySelector('rest') && !note.querySelector('chord'))
      .slice(0, 4)
      .map(note => {
        const step = note.querySelector('pitch > step')?.textContent;
        const octave = note.querySelector('pitch > octave')?.textContent;
        const alter = note.querySelector('pitch > alter')?.textContent || 0;
        if (!step || octave === undefined) return null;
        const signal = Number(alter) === 1 ? '♯' : Number(alter) === -1 ? '♭' : '';
        return { name: `${noteNames[step] || step}${signal}`, freq: frequency(step, alter, octave), y: 145 - Math.max(-2, Math.min(3, Number(octave) - 4)) * 10, tab: 'posição a definir' };
      })
      .filter(Boolean);
    if (!read.length) throw new Error('nenhuma nota tocável foi encontrada');
    notes = read;
    redrawScore(); clear();
    importInfo.textContent = `✓ ${fileName}: as ${notes.length} primeiras notas foram abertas para prática. Confira a posição no violão antes de tocar.`;
    status.textContent = 'Partitura carregada. Escolha quantas notas você toca e comece o compasso.';
  }

  async function openFile(file) {
    if (!file) return;
    const name = file.name.toLowerCase();
    try {
      if (name.endsWith('.xml') || name.endsWith('.musicxml')) {
        parseMusicXml(await file.text(), file.name);
        return;
      }
      if (name.endsWith('.mxl')) {
        if (!window.fflate) throw new Error('leitor MXL não foi carregado');
        const files = window.fflate.unzipSync(new Uint8Array(await file.arrayBuffer()));
        const xmlName = Object.keys(files).find(item => /\.musicxml$|\.xml$/i.test(item));
        if (!xmlName) throw new Error('não há MusicXML dentro deste MXL');
        parseMusicXml(window.fflate.strFromU8(files[xmlName]), file.name);
        return;
      }
      if (name.endsWith('.pdf')) {
        const url = URL.createObjectURL(file);
        window.open(url, '_blank', 'noopener');
        importInfo.textContent = `PDF aberto somente no seu aparelho para consulta. Para usar as notas na prática, selecione também a versão MusicXML/.xml ou faça a conversão e confira o resultado.`;
        return;
      }
      throw new Error('tipo de arquivo não reconhecido');
    } catch (error) {
      importInfo.textContent = `Não foi possível abrir “${file.name}”: ${error.message}.`;
    }
  }

  bpm.addEventListener('input', setMetro);
  metroMode.addEventListener('change', setMetro);
  metroVolume.addEventListener('input', setMetro);
  $('demo').addEventListener('click', () => play(true));
  $('start').addEventListener('click', () => play(false));
  $('stop').addEventListener('click', () => stop());
  student.addEventListener('change', () => { clear(); status.textContent = 'Configuração atualizada. Clique em “Começar compasso”.'; });
  $('openLibrary').addEventListener('click', () => { window.parent.location.hash = '#school28-biblioteca'; });
  scoreFile.addEventListener('change', event => openFile(event.target.files[0]));
  redrawScore();
  setMetro();
})();
