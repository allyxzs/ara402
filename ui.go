package main

// Interface própria: manifesto de carga afixado no porão — tábuas de
// madeira, cantoneiras de ferro com rebites, papel de manifesto pautado
// e carimbos de conferência. Sem fontes, imagens ou scripts externos.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 402 · Lastro — manifesto de dependências</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 28px 18px 48px;
    font-family: Georgia, "Times New Roman", serif; color: #2b2118;
    background:
      repeating-linear-gradient(0deg, #3a2c1e 0 54px, #2e2216 54px 57px),
      #33271a;
  }
  .folha {
    max-width: 920px; margin: 0 auto; background: #f3ead6;
    border: 3px solid #1f1a15; outline: 6px solid #4a3a28;
    box-shadow: 0 18px 40px rgba(0,0,0,.55); padding: 0 0 30px;
    position: relative;
  }
  .rebite { position:absolute; width:13px; height:13px; border-radius:50%;
    background: radial-gradient(circle at 35% 30%, #cfd4d6, #6d7478 55%, #33383b);
    border:1px solid #191d1f; }
  .r1{top:10px;left:10px}.r2{top:10px;right:10px}.r3{bottom:10px;left:10px}.r4{bottom:10px;right:10px}
  header { text-align:center; padding: 34px 40px 8px; border-bottom: 3px double #6b543a; margin: 0 34px; }
  header .navio { font-size: 13px; letter-spacing: 4px; text-transform: uppercase; color:#7a5c38; }
  h1 { margin: 6px 0 2px; font-size: 52px; letter-spacing: 6px; font-weight: 700; }
  h1 small { font-size: 20px; letter-spacing: 2px; color:#7a5c38; }
  .slogan { font-style: italic; color:#5c4630; margin: 4px 0 14px; font-size: 18px; }
  .carimbo {
    display:inline-block; transform: rotate(-4deg); border:3px solid #8a3b2a; color:#8a3b2a;
    padding: 3px 14px; font-family: "Courier New", monospace; font-weight:bold;
    letter-spacing:2px; text-transform:uppercase; font-size:13px; opacity:.85; margin-bottom:16px;
  }
  section { padding: 18px 40px 0; }
  h2 { font-size: 19px; letter-spacing:2px; text-transform:uppercase; color:#4c3822;
       border-bottom:1px solid #b39b72; padding-bottom:5px; margin:22px 0 12px; }
  p { line-height:1.55; }
  .conferencia { display:flex; gap:10px; flex-wrap:wrap; align-items:stretch; }
  input[type=text] {
    flex:1 1 340px; padding:11px 13px; font-family:"Courier New",monospace; font-size:15px;
    background:#fffaf0; border:2px solid #6b543a; color:#2b2118;
  }
  button {
    padding:11px 20px; font-family:Georgia,serif; font-size:15px; letter-spacing:1px;
    background:#4a3a28; color:#f3ead6; border:2px solid #241b12; cursor:pointer;
  }
  button:hover { background:#5d4832; }
  button.secundario { background:#e7dbc2; color:#4c3822; }
  .nota { font-size:14px; color:#6b543a; font-style:italic; }
  .resumo { display:grid; grid-template-columns:repeat(auto-fit,minmax(150px,1fr)); gap:12px; margin-top:6px; }
  .caixa {
    border:2px solid #6b543a; background:#efe3c8; padding:12px 14px; text-align:center;
    box-shadow: inset 0 0 0 3px #f3ead6, inset 0 0 0 5px #c9b48c;
  }
  .caixa b { display:block; font-size:34px; font-family:"Courier New",monospace; }
  .caixa span { font-size:12px; letter-spacing:2px; text-transform:uppercase; color:#7a5c38; }
  table { width:100%; border-collapse:collapse; font-family:"Courier New",monospace; font-size:14px;
          background: repeating-linear-gradient(0deg,#fffaf0 0 27px,#f1e7cf 27px 28px); }
  th { text-align:left; background:#4a3a28; color:#f3ead6; padding:7px 10px; letter-spacing:1px; font-family:Georgia,serif; }
  td { padding:5px 10px; border-bottom:1px solid #d8c8a4; vertical-align:top; }
  .vazio { font-style:italic; color:#6b543a; font-family:Georgia,serif; }
  .erro { border:2px solid #8a3b2a; color:#8a3b2a; padding:10px 14px; font-family:"Courier New",monospace; display:none; }
  footer { text-align:center; color:#7a5c38; font-size:14px; padding:26px 40px 0; font-style:italic; }
  code { font-family:"Courier New",monospace; background:#e7dbc2; padding:1px 5px; }
</style>
</head>
<body>
<div class="folha">
  <span class="rebite r1"></span><span class="rebite r2"></span>
  <span class="rebite r3"></span><span class="rebite r4"></span>
  <header>
    <div class="navio">Manifesto de carga · porão nº 402</div>
    <h1>LASTRO <small>ARA 402</small></h1>
    <p class="slogan">O peso de cada dependência, conferido no porão</p>
    <span class="carimbo">Auditoria offline · sem rede</span>
  </header>

  <section>
    <p>Cada dependência é um caixote no porão: este manifesto confere o que foi
    embarcado nos <code>package.json</code>, <code>package-lock.json</code>,
    <code>requirements.txt</code>, <code>pyproject.toml</code>, <code>Cargo.toml</code>
    e <code>go.mod</code> de uma pasta — duplicadas, versões que divergem entre
    manifestos, licenças declaradas, caixotes que ninguém abre (sem uso aparente
    nos imports) e amarrações frouxas (sem pin de versão).
    Nada sai desta máquina e nenhum código analisado é executado.</p>
    <div class="conferencia">
      <input type="text" id="pasta" placeholder="/caminho/para/o/projeto" aria-label="Pasta do projeto">
      <button id="conferir">Conferir a carga</button>
      <button id="demo" class="secundario">Ver o porão de exemplo</button>
    </div>
    <p class="nota">A pasta é lida localmente pelo servidor em 127.0.0.1:4020.
    O “sem uso aparente” é heurística de imports — confira antes de desembarcar.</p>
    <div class="erro" id="erro"></div>
  </section>

  <section id="resultado" hidden>
    <h2>Resumo da conferência</h2>
    <div class="resumo" id="resumo"></div>
    <p class="nota" id="meta"></p>
    <div id="tabelas"></div>
  </section>

  <footer>ARA 402 Lastro · família 4xx — ferramentas de dev locais e privadas ·
  API JSON em <code>/api/demo</code>, <code>/api/scan?path=…</code> e <code>/api/health</code></footer>
</div>
<script>
const $ = id => document.getElementById(id);
function esc(s){ const d=document.createElement('div'); d.textContent=String(s==null?'':s); return d.innerHTML; }
function tabela(titulo, cabecalho, linhas){
  let h = '<h2>'+esc(titulo)+' ('+linhas.length+')</h2>';
  if(!linhas.length) return h + '<p class="vazio">Nada a registrar nesta página do manifesto.</p>';
  h += '<table><tr>' + cabecalho.map(c=>'<th>'+esc(c)+'</th>').join('') + '</tr>';
  for(const l of linhas) h += '<tr>' + l.map(c=>'<td>'+esc(c)+'</td>').join('') + '</tr>';
  return h + '</table>';
}
function mostrar(rep){
  $('erro').style.display='none';
  $('resultado').hidden=false;
  const caixas=[
    [rep.total_dependencies,'dependências'],[rep.unique_names,'nomes únicos'],
    [rep.duplicates.length,'duplicadas'],[rep.divergences.length,'divergências'],
    [rep.unpinned.length,'sem pin'],[rep.unused_apparent.length,'sem uso aparente']];
  $('resumo').innerHTML = caixas.map(c=>'<div class="caixa"><b>'+c[0]+'</b><span>'+esc(c[1])+'</span></div>').join('');
  $('meta').textContent = 'Pasta: '+rep.dir+' · manifestos: '+rep.manifests.join(', ')+
    ' · arquivos de código lidos: '+rep.code_files_scanned+
    (rep.warnings.length ? ' · avisos: '+rep.warnings.join('; ') : '');
  $('tabelas').innerHTML =
    tabela('Duplicadas no mesmo manifesto',['Pacote','Manifesto','Declarações','Versões'],
      rep.duplicates.map(d=>[d.name,d.source,d.count,d.versions.join(', ')])) +
    tabela('Versões divergentes entre manifestos',['Pacote','Versões','Manifestos'],
      rep.divergences.map(d=>[d.name,d.versions.join(' vs '),d.sources.join(', ')])) +
    tabela('Licenças declaradas',['Pacote','Manifesto','Licença'],
      rep.licenses.map(l=>[l.package,l.source,l.license])) +
    '<p class="nota">Sem licença declarada no manifesto: '+
      esc(rep.missing_license_manifests.join(', ')||'nenhum')+'</p>' +
    tabela('Sem pin de versão',['Pacote','Versão declarada','Manifesto'],
      rep.unpinned.map(d=>[d.name,d.version||'(sem versão)',d.source])) +
    tabela('Sem uso aparente (heurística)',['Pacote','Manifesto'],
      rep.unused_apparent.map(d=>[d.name,d.source])) +
    tabela('Carga completa',['Pacote','Versão','Ecossistema','Manifesto','Pin'],
      rep.dependencies.map(d=>[d.name,d.version||'(sem versão)',d.kind,d.source,d.pinned?'sim':'não']));
}
async function buscar(url, opcoes){
  try{
    const r = await fetch(url, opcoes);
    const dados = await r.json();
    if(!r.ok) throw new Error(dados.error || ('HTTP '+r.status));
    mostrar(dados);
  }catch(e){
    $('erro').textContent = 'Não foi possível conferir: ' + e.message;
    $('erro').style.display='block';
  }
}
$('demo').addEventListener('click', ()=>buscar('/api/demo'));
$('conferir').addEventListener('click', ()=>{
  const pasta = $('pasta').value.trim();
  if(!pasta){ $('erro').textContent='Informe o caminho da pasta do projeto.'; $('erro').style.display='block'; return; }
  buscar('/api/scan', {method:'POST', headers:{'Content-Type':'application/json'},
                       body: JSON.stringify({path:pasta})});
});
buscar('/api/demo');
</script>
</body>
</html>
`
