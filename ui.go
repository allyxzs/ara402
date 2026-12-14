package main

// Interface própria: manifesto de carga de navio antigo, como folha de
// alfândega — papel pautado com furos de fichário e margem vermelha,
// campos de formulário preenchidos à máquina de escrever, balança de
// ponteiro com o peso total da carga, romaneio com linhas de pontilhado
// ligando item e peso, e carimbos rotacionados de conferência.
// Sem fontes, imagens ou scripts externos: só pilhas do sistema e SVG
// desenhado à mão.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 402 · Lastro — Manifesto de carga</title>
<style>
  * { box-sizing: border-box; }
  :root {
    --tinta:#2a2118; --tinta-suave:#5c4630; --linha:#b7a67f;
    --azul-carimbo:#274b73; --vermelho-carimbo:#9c3226; --ocre-carimbo:#8a5a14;
  }
  body {
    margin:0; padding:34px 16px 56px; color:var(--tinta);
    font-family:Georgia,"Times New Roman",Times,serif;
    /* mata-borrão verde-escuro da mesa da alfândega */
    background:
      radial-gradient(1200px 600px at 50% -10%, #2e4438 0, transparent 60%),
      repeating-linear-gradient(45deg, rgba(255,255,255,.015) 0 6px, transparent 6px 12px),
      #22332a;
  }
  .folha {
    position:relative; max-width:980px; margin:0 auto;
    padding:30px 44px 34px 92px;
    background:
      /* margem vermelha dupla */
      linear-gradient(90deg, transparent 0 66px, rgba(156,50,38,.55) 66px 67px,
        transparent 67px 70px, rgba(156,50,38,.35) 70px 71px, transparent 71px),
      /* pauta azulada */
      repeating-linear-gradient(0deg, transparent 0 27px, rgba(80,110,150,.16) 27px 28px),
      /* dobra no meio da folha */
      linear-gradient(90deg, transparent 49.6%, rgba(90,70,40,.10) 50%, transparent 50.4%),
      #f6efdb;
    border:1px solid #cbbd97;
    box-shadow:0 24px 50px rgba(0,0,0,.55), 0 3px 0 #e9dfc6, 0 6px 0 #ddd0ac;
  }
  .furos { /* furos de fichário na borda esquerda */
    position:absolute; left:0; top:0; bottom:0; width:34px; pointer-events:none;
    background:radial-gradient(circle at 17px 28px, #22332a 7px, rgba(60,45,25,.45) 8px, transparent 9.5px);
    background-size:34px 84px; background-repeat:repeat-y;
  }
  .mancha { /* anel de xícara de café do conferente */
    position:absolute; right:36px; bottom:120px; width:118px; height:118px;
    border:9px solid rgba(146,94,42,.13); border-radius:50%;
    filter:blur(1px); pointer-events:none;
  }
  /* ---------- cabeçalho de formulário impresso ---------- */
  .timbre {
    display:flex; justify-content:space-between; gap:16px; flex-wrap:wrap;
    font-size:12px; letter-spacing:3px; text-transform:uppercase; color:var(--tinta-suave);
    border-bottom:3px double var(--tinta-suave); padding-bottom:8px;
  }
  .cabeca { display:flex; gap:28px; align-items:flex-start; margin-top:14px; }
  .cabeca .titulo { flex:1 1 auto; min-width:260px; }
  h1 { margin:0; font-size:64px; line-height:.95; letter-spacing:10px; font-weight:700; }
  h1 small { display:block; font-size:15px; letter-spacing:5px; color:var(--tinta-suave); margin-top:6px; }
  .slogan { font-style:italic; font-size:19px; color:var(--tinta-suave); margin:10px 0 0; }
  .balanca { flex:0 0 230px; text-align:center; }
  .balanca figcaption {
    font-size:11px; letter-spacing:3px; text-transform:uppercase; color:var(--tinta-suave);
  }
  .balanca .peso { font-family:"Courier New",Courier,monospace; font-weight:bold; font-size:22px; }
  #ponteiro { transform-origin:110px 104px; transition:transform 1.1s cubic-bezier(.2,1.6,.4,1); }
  /* campos do formulário, preenchidos à máquina */
  .campos {
    display:grid; grid-template-columns:2fr 1.4fr 1fr 1.2fr; gap:0;
    border:2px solid var(--tinta-suave); margin-top:18px; background:rgba(255,252,240,.45);
  }
  .campo { padding:7px 12px 9px; border-right:1px solid var(--linha); min-width:0; }
  .campo:last-child { border-right:0; }
  .campo span { display:block; font-size:10.5px; letter-spacing:2.5px;
    text-transform:uppercase; color:var(--tinta-suave); }
  .campo b { font-family:"Courier New",Courier,monospace; font-size:15px; font-weight:bold;
    white-space:nowrap; overflow:hidden; text-overflow:ellipsis; display:block; }
  /* ---------- despacho: entrada da pasta ---------- */
  .despacho { margin-top:24px; }
  .despacho label { font-size:12px; letter-spacing:3px; text-transform:uppercase; color:var(--tinta-suave); }
  .despacho .linha-form { display:flex; gap:14px; flex-wrap:wrap; align-items:flex-end; margin-top:4px; }
  input[type=text] {
    flex:1 1 320px; padding:6px 4px; font-family:"Courier New",Courier,monospace; font-size:17px;
    color:var(--tinta); background:transparent; border:0; border-bottom:2px dashed var(--tinta-suave);
    border-radius:0;
  }
  input[type=text]::placeholder { color:#8a7550; }
  button {
    padding:9px 18px; cursor:pointer; font-family:Georgia,serif; font-size:15px; letter-spacing:1px;
    color:#f6efdb; background:#33475e; border:2px solid #1d2c3d;
    box-shadow:2px 2px 0 rgba(42,33,24,.45);
  }
  button:hover { background:#3e5874; }
  button.secundario { background:transparent; color:var(--tinta); border:2px dashed var(--tinta-suave); box-shadow:none; }
  button.secundario:hover { background:rgba(255,252,240,.6); }
  :focus-visible { outline:3px solid var(--azul-carimbo); outline-offset:2px; }
  .nota { font-size:14.5px; color:var(--tinta-suave); font-style:italic; line-height:1.5; }
  .erro { display:none; border:2px solid var(--vermelho-carimbo); color:var(--vermelho-carimbo);
    padding:10px 14px; font-family:"Courier New",Courier,monospace; margin-top:14px;
    background:rgba(255,248,238,.7); }
  /* ---------- carimbos ---------- */
  #resultado { position:relative; margin-top:8px; }
  .carimbos { position:absolute; top:6px; right:-6px; width:252px; pointer-events:none; z-index:3; }
  .carimbo {
    display:block; width:max-content; max-width:100%; margin:0 0 14px auto;
    padding:5px 14px 6px; text-align:center;
    font-family:"Courier New",Courier,monospace; font-weight:bold; font-size:19px;
    letter-spacing:4px; text-transform:uppercase;
    border:3px solid currentColor; outline:1.5px solid currentColor; outline-offset:-7px;
    mix-blend-mode:multiply; opacity:.88;
    animation:carimbar .35s ease-out both;
  }
  .carimbo small { display:block; font-size:10px; letter-spacing:2.5px; margin-top:1px; }
  .carimbo.azul { color:var(--azul-carimbo); transform:rotate(-5deg); }
  .carimbo.vermelho { color:var(--vermelho-carimbo); transform:rotate(3.5deg); }
  .carimbo.ocre { color:var(--ocre-carimbo); transform:rotate(-2.5deg); }
  @keyframes carimbar {
    from { transform:scale(1.7) rotate(0deg); opacity:0; }
    to { opacity:.88; }
  }
  @media (prefers-reduced-motion: reduce) {
    .carimbo { animation:none; }
    #ponteiro { transition:none; }
  }
  /* ---------- totais escriturados (sem cartões: livro-caixa) ---------- */
  h2.secao {
    font-size:15px; letter-spacing:3.5px; text-transform:uppercase; color:var(--tinta);
    border-bottom:3px double var(--tinta-suave); padding-bottom:6px; margin:30px 0 10px;
  }
  .totais { width:calc(100% - 268px); min-width:300px; }
  .total-linha, .romaneio li {
    display:flex; align-items:baseline; gap:10px; line-height:28px;
  }
  .pontos { flex:1 1 24px; border-bottom:2px dotted #9a855e; transform:translateY(-5px); min-width:24px; }
  .total-linha .rotulo { font-variant:small-caps; letter-spacing:1px; font-size:17px; }
  .total-linha .valor { font-family:"Courier New",Courier,monospace; font-weight:bold; font-size:20px; }
  .total-linha.final { border-top:1px solid var(--tinta-suave); margin-top:4px; padding-top:2px; }
  .total-linha.final .valor { border-bottom:4px double var(--tinta); }
  .meta { font-family:"Courier New",Courier,monospace; font-size:13.5px; color:var(--tinta-suave);
    margin-top:12px; line-height:1.6; overflow-wrap:anywhere; }
  .aviso-margem {
    font-family:"Segoe Script","Bradley Hand","Comic Sans MS",cursive;
    color:var(--vermelho-carimbo); font-size:17px; transform:rotate(-1.6deg);
    margin:14px 0 0 6px;
  }
  /* ---------- romaneio ---------- */
  .item { margin-top:26px; }
  .item > h3 {
    display:flex; align-items:baseline; gap:12px; margin:0 0 6px;
    font-size:16px; letter-spacing:2px; text-transform:uppercase;
    border-top:2px solid var(--tinta); padding-top:10px;
  }
  .item .numero {
    font-family:"Courier New",Courier,monospace; font-size:13px; letter-spacing:1px;
    border:1.5px solid var(--tinta); padding:1px 7px; white-space:nowrap;
  }
  .item .quantidade { font-family:"Courier New",Courier,monospace; font-weight:bold; font-size:18px; }
  .romaneio { list-style:none; margin:0; padding:0 0 0 4px;
    font-family:"Courier New",Courier,monospace; font-size:14.5px; }
  .romaneio .mercadoria { overflow-wrap:anywhere; }
  .romaneio .mercadoria small { color:var(--tinta-suave); font-family:Georgia,serif; font-style:italic; font-size:13px; }
  .romaneio .peso-item { font-weight:bold; white-space:nowrap; }
  .romaneio .peso-item .sem-pin { color:var(--vermelho-carimbo); }
  .vazio { font-style:italic; color:var(--tinta-suave); margin:2px 0 0 4px; line-height:28px; }
  /* ---------- assinatura ---------- */
  footer { margin-top:44px; }
  .assinaturas { display:flex; gap:48px; flex-wrap:wrap; }
  .assinatura { flex:1 1 220px; }
  .assinatura .nome {
    font-family:"Segoe Script","Bradley Hand","Comic Sans MS",cursive;
    font-size:21px; color:#33475e; transform:rotate(-2deg); display:block; margin-bottom:2px;
  }
  .assinatura .risco { border-top:1.5px solid var(--tinta-suave); padding-top:5px;
    font-size:11px; letter-spacing:2.5px; text-transform:uppercase; color:var(--tinta-suave); }
  .rodape { margin-top:26px; font-size:13.5px; color:var(--tinta-suave); font-style:italic; line-height:1.6; }
  code { font-family:"Courier New",Courier,monospace; font-size:.92em; }
  @media (max-width:760px) {
    .folha { padding:24px 20px 28px 52px; }
    h1 { font-size:44px; letter-spacing:6px; }
    .cabeca { flex-direction:column; }
    .balanca { margin:0 auto; }
    .campos { grid-template-columns:1fr 1fr; }
    .campo { border-bottom:1px solid var(--linha); }
    .totais { width:100%; min-width:0; }
    .carimbos { position:static; width:auto; display:flex; flex-wrap:wrap; gap:10px; margin:14px 0 4px; }
    .carimbo { margin:0; font-size:16px; }
  }
</style>
</head>
<body>
<main class="folha">
  <div class="furos" aria-hidden="true"></div>
  <div class="mancha" aria-hidden="true"></div>

  <div class="timbre">
    <span>Alfândega do porto · conferência de carga</span>
    <span>Formulário nº 402-A</span>
  </div>

  <div class="cabeca">
    <div class="titulo">
      <h1>LASTRO<small>ARA 402 · MANIFESTO DE DEPENDÊNCIAS</small></h1>
      <p class="slogan">O peso de cada dependência, conferido no porão</p>
      <p class="nota">Cada dependência é um caixote embarcado: este manifesto confere os
      <code>package.json</code>, <code>package-lock.json</code>, <code>requirements.txt</code>,
      <code>pyproject.toml</code>, <code>Cargo.toml</code> e <code>go.mod</code> de uma pasta —
      carga duplicada, versões que divergem entre manifestos, licenças declaradas,
      caixotes que ninguém abre e amarrações frouxas, sem pin. Nada sai desta
      máquina e nenhum código analisado é executado.</p>
    </div>

    <figure class="balanca" aria-label="Balança de ponteiro com o peso total da carga">
      <svg width="220" height="132" viewBox="0 0 220 132" role="img"
           aria-label="Mostrador da balança do porão">
        <path d="M22 104 A 92 92 0 0 1 198 104" fill="rgba(255,252,240,.55)"
              stroke="#5c4630" stroke-width="2.5"/>
        <path d="M34 104 A 80 80 0 0 1 186 104" fill="none" stroke="#b7a67f" stroke-width="1"/>
        <g id="marcas" stroke="#5c4630"></g>
        <text x="30" y="122" font-family="Courier New, monospace" font-size="12" fill="#5c4630">0</text>
        <text x="98" y="30" font-family="Courier New, monospace" font-size="12" fill="#5c4630">30</text>
        <text x="176" y="122" font-family="Courier New, monospace" font-size="12" fill="#5c4630">60+</text>
        <g id="ponteiro">
          <line x1="110" y1="104" x2="110" y2="34" stroke="#9c3226" stroke-width="3"/>
          <line x1="110" y1="104" x2="110" y2="118" stroke="#9c3226" stroke-width="5"/>
        </g>
        <circle cx="110" cy="104" r="8" fill="#33475e" stroke="#1d2c3d" stroke-width="2"/>
        <circle cx="110" cy="104" r="2.5" fill="#f6efdb"/>
      </svg>
      <figcaption>Peso total da carga</figcaption>
      <div class="peso"><span id="peso-total">—</span> dependências</div>
    </figure>
  </div>

  <div class="campos" aria-label="Campos do manifesto">
    <div class="campo"><span>Navio / pasta</span><b id="campo-pasta">aguardando despacho…</b></div>
    <div class="campo"><span>Manifestos a bordo</span><b id="campo-manifestos">—</b></div>
    <div class="campo"><span>Código lido</span><b id="campo-codigo">—</b></div>
    <div class="campo"><span>Porto de conferência</span><b>127.0.0.1:4020</b></div>
  </div>

  <form class="despacho" id="despacho">
    <label for="pasta">Despacho — pasta do projeto a conferir</label>
    <div class="linha-form">
      <input type="text" id="pasta" placeholder="/caminho/para/o/projeto" autocomplete="off">
      <button type="submit">Conferir a carga</button>
      <button type="button" id="demo" class="secundario">Ver o porão de exemplo</button>
    </div>
    <p class="nota">A leitura é local, feita pelo servidor em 127.0.0.1:4020.
    O “sem uso aparente” é heurística de imports — confira antes de desembarcar.</p>
    <div class="erro" id="erro" role="alert"></div>
  </form>

  <section id="resultado" hidden aria-live="polite">
    <div class="carimbos" id="carimbos" aria-hidden="true"></div>
    <h2 class="secao">Totais escriturados</h2>
    <div class="totais" id="totais"></div>
    <p class="meta" id="meta"></p>
    <div id="avisos"></div>
    <div id="romaneio"></div>
  </section>

  <footer>
    <div class="assinaturas">
      <div class="assinatura">
        <span class="nome">conferente do porão</span>
        <div class="risco">Assinatura do conferente</div>
      </div>
      <div class="assinatura">
        <span class="nome">ARA 402 · Lastro</span>
        <div class="risco">Carimbo e data da alfândega</div>
      </div>
    </div>
    <p class="rodape">Família ARA 4xx — ferramentas de dev locais e privadas.
    API JSON em <code>/api/demo</code>, <code>/api/scan?path=…</code> e
    <code>/api/health</code>, somente nesta máquina.</p>
  </footer>
</main>

<script>
const $ = id => document.getElementById(id);
function esc(s){ const d=document.createElement('div'); d.textContent=String(s==null?'':s); return d.innerHTML; }

/* marcas do mostrador da balança, desenhadas à mão via SVG */
(function marcas(){
  let h='';
  for(let i=0;i<=12;i++){
    const ang = Math.PI - i*(Math.PI/12), maior = i%3===0;
    const r1 = maior?74:80, r2 = 88;
    const x1=110+Math.cos(ang)*r1, y1=104-Math.sin(ang)*r1;
    const x2=110+Math.cos(ang)*r2, y2=104-Math.sin(ang)*r2;
    h += '<line x1="'+x1.toFixed(1)+'" y1="'+y1.toFixed(1)+'" x2="'+x2.toFixed(1)+
         '" y2="'+y2.toFixed(1)+'" stroke-width="'+(maior?2.4:1.2)+'"/>';
  }
  $('marcas').innerHTML = h;
})();

function linhaRomaneio(mercadoria, detalhe, peso){
  return '<li><span class="mercadoria">'+esc(mercadoria)+
    (detalhe ? ' <small>'+esc(detalhe)+'</small>' : '')+
    '</span><span class="pontos" aria-hidden="true"></span>'+
    '<span class="peso-item">'+peso+'</span></li>';
}
function item(numero, titulo, linhas){
  let h = '<div class="item"><h3><span class="numero">ITEM '+numero+'</span>'+
    '<span>'+esc(titulo)+'</span><span class="pontos" aria-hidden="true"></span>'+
    '<span class="quantidade">'+linhas.length+'</span></h3>';
  if(!linhas.length) return h + '<p class="vazio">— nada a registrar nesta página do manifesto —</p></div>';
  return h + '<ul class="romaneio">' + linhas.join('') + '</ul></div>';
}
function carimbo(classe, texto, sub){
  return '<span class="carimbo '+classe+'">'+esc(texto)+
    (sub ? '<small>'+esc(sub)+'</small>' : '') + '</span>';
}

function mostrar(rep){
  $('erro').style.display='none';
  $('resultado').hidden=false;

  /* campos do formulário, preenchidos à máquina */
  $('campo-pasta').textContent = rep.dir;
  $('campo-pasta').title = rep.dir;
  $('campo-manifestos').textContent = rep.manifests.length + ' — ' + rep.manifests.join(', ');
  $('campo-manifestos').title = rep.manifests.join(', ');
  $('campo-codigo').textContent = rep.code_files_scanned + ' arquivos';

  /* ponteiro da balança: 0 a 60+ dependências */
  const fracao = Math.min(rep.total_dependencies, 60) / 60;
  $('ponteiro').style.transform = 'rotate(' + (-82 + fracao*164).toFixed(1) + 'deg)';
  $('peso-total').textContent = rep.total_dependencies;

  /* carimbos conforme o que a conferência encontrou */
  let selos = carimbo('azul', 'Conferido', 'auditoria offline · sem rede');
  if(rep.divergences.length)
    selos += carimbo('vermelho', 'Divergência', rep.divergences.length + ' versão(ões) em conflito');
  if(rep.unpinned.length)
    selos += carimbo('ocre', 'Sem lastro', rep.unpinned.length + ' amarração(ões) frouxa(s)');
  $('carimbos').innerHTML = selos;

  /* totais como livro-caixa, com pontilhado até o valor */
  const totais = [
    ['Dependências declaradas', rep.total_dependencies, false],
    ['Nomes únicos a bordo', rep.unique_names, false],
    ['Duplicadas no mesmo manifesto', rep.duplicates.length, false],
    ['Versões divergentes', rep.divergences.length, false],
    ['Sem pin de versão', rep.unpinned.length, false],
    ['Sem uso aparente', rep.unused_apparent.length, false],
    ['Licenças declaradas', rep.licenses.length, true]
  ];
  $('totais').innerHTML = totais.map(function(t){
    return '<div class="total-linha'+(t[2]?' final':'')+'"><span class="rotulo">'+esc(t[0])+
      '</span><span class="pontos" aria-hidden="true"></span>'+
      '<span class="valor">'+t[1]+'</span></div>';
  }).join('');

  const porEco = Object.keys(rep.by_kind).sort().map(function(k){
    return k+'='+rep.by_kind[k];
  }).join(' · ');
  $('meta').textContent = 'por ecossistema: ' + porEco +
    ' · sem licença declarada no manifesto: ' +
    (rep.missing_license_manifests.join(', ') || 'nenhum');
  $('avisos').innerHTML = rep.warnings.map(function(w){
    return '<p class="aviso-margem">atenção: ' + esc(w) + '</p>';
  }).join('');

  $('romaneio').innerHTML =
    item('01', 'Carga duplicada no mesmo manifesto',
      rep.duplicates.map(function(d){
        return linhaRomaneio(d.name, 'em ' + d.source, esc(d.count + '× · ' + d.versions.join(', ')));
      })) +
    item('02', 'Versões divergentes entre manifestos',
      rep.divergences.map(function(d){
        return linhaRomaneio(d.name, 'em ' + d.sources.join(', '), esc(d.versions.join(' vs ')));
      })) +
    item('03', 'Licenças declaradas',
      rep.licenses.map(function(l){
        return linhaRomaneio(l.package, 'em ' + l.source, esc(l.license));
      })) +
    item('04', 'Amarrações frouxas — sem pin de versão',
      rep.unpinned.map(function(d){
        return linhaRomaneio(d.name, 'em ' + d.source,
          esc(d.version || '(sem versão)') + ' <span class="sem-pin">sem pin</span>');
      })) +
    item('05', 'Caixotes que ninguém abre — sem uso aparente',
      rep.unused_apparent.map(function(d){
        return linhaRomaneio(d.name, 'em ' + d.source, esc(d.version || '(sem versão)'));
      })) +
    item('06', 'Romaneio completo da carga',
      rep.dependencies.map(function(d){
        return linhaRomaneio(d.name, d.kind + ' · ' + d.source + (d.dev ? ' · dev' : ''),
          esc(d.version || '(sem versão)') +
          (d.pinned ? '' : ' <span class="sem-pin">sem pin</span>'));
      }));
}

async function buscar(url, opcoes){
  try{
    const r = await fetch(url, opcoes);
    const dados = await r.json();
    if(!r.ok) throw new Error(dados.error || ('HTTP ' + r.status));
    mostrar(dados);
  }catch(e){
    $('erro').textContent = 'Não foi possível conferir: ' + e.message;
    $('erro').style.display = 'block';
  }
}
$('demo').addEventListener('click', function(){ buscar('/api/demo'); });
$('despacho').addEventListener('submit', function(ev){
  ev.preventDefault();
  const pasta = $('pasta').value.trim();
  if(!pasta){
    $('erro').textContent = 'Informe o caminho da pasta do projeto.';
    $('erro').style.display = 'block';
    return;
  }
  buscar('/api/scan', {method:'POST', headers:{'Content-Type':'application/json'},
                       body: JSON.stringify({path:pasta})});
});
buscar('/api/demo');
</script>
</body>
</html>
`
