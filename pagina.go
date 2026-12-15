package main

import (
	"encoding/json"
	"fmt"
	"html"
	"sort"
	"strings"
)

// paginaHTML monta o formulário em papel carbono: folha branca
// (origem) sobre carbono escuro e as vias rosa, amarela e azul da
// réplica, deslocadas como numa pilha de verdade. Digitar na folha
// branca faz a escrita aparecer, mais fraca, nas cópias; carimbar
// percorre as mudanças reais da demo. Abaixo, o resumo conferido e o
// log em JSON editável (segredos mascarados) chamando /api/replicar.
func paginaHTML() string {
	log, res := demoResultado()

	// Eventos da demo em ordem de seq, com o destino de cada um.
	aplicados := map[int]bool{}
	for _, s := range res.OrdemAplicada {
		aplicados[s] = true
	}
	segurados := map[int]bool{}
	for _, s := range res.Segurados {
		segurados[s] = true
	}
	porSeq := map[int]Evento{}
	for _, ev := range log.Eventos {
		if _, existe := porSeq[ev.Seq]; !existe {
			porSeq[ev.Seq] = ev
		}
	}
	seqs := make([]int, 0, len(porSeq))
	for s := range porSeq {
		seqs = append(seqs, s)
	}
	sort.Ints(seqs)
	type eventoUI struct {
		Seq    int    `json:"seq"`
		Tabela string `json:"tabela"`
		Chave  string `json:"chave"`
		Op     string `json:"op"`
		Status string `json:"status"`
	}
	eventos := []eventoUI{}
	for _, s := range seqs {
		status := "CONFLITO"
		if aplicados[s] {
			status = "REPLICADO"
		} else if segurados[s] {
			status = "SEGURADO"
		}
		ev := porSeq[s]
		eventos = append(eventos, eventoUI{s, ev.Tabela, ev.Chave, ev.Operacao, status})
	}
	eventosJSON, _ := json.Marshal(eventos)

	// JSON editável com segredos já mascarados (nunca o valor cru).
	mascarado := *log
	mascarado.Eventos = append([]Evento{}, log.Eventos...)
	for i := range mascarado.Eventos {
		if mascarado.Eventos[i].Antes != nil {
			mascarado.Eventos[i].Antes = mascararMapa(mascarado.Eventos[i].Antes)
		}
		if mascarado.Eventos[i].Depois != nil {
			mascarado.Eventos[i].Depois = mascararMapa(mascarado.Eventos[i].Depois)
		}
	}
	jsonEditavel, _ := json.MarshalIndent(mascarado, "", "  ")

	resumo := fmt.Sprintf("%d recebidos · %d aplicados · %d duplicado ignorado · %d fora de ordem reordenados · buraco no seq %s (segurados %s) · %d conflitos · atraso médio %s · p95 %s · máx %s · estado final: %d registros",
		res.Recebidos, res.Aplicados, res.DuplicadosIgnorados, res.ForaDeOrdem,
		juntarSeqs(res.Buracos), juntarSeqs(res.Segurados), len(res.Conflitos),
		formatarMs(res.Atraso.MediaMs), formatarMs(res.Atraso.P95Ms), formatarMs(res.Atraso.MaximoMs),
		res.TotalRegistros)

	pagina := modeloPagina
	pagina = strings.Replace(pagina, "__RESUMO__", html.EscapeString(resumo), 1)
	pagina = strings.Replace(pagina, "__ESTADO__", html.EscapeString(resumoTexto(res)), 1)
	pagina = strings.Replace(pagina, "__JSON__", html.EscapeString(string(jsonEditavel)), 1)
	pagina = strings.Replace(pagina, "__EVENTOS__", string(eventosJSON), 1)
	return pagina
}

const modeloPagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 676 — Réplica de Dados · papel carbono</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; padding:22px 16px 34px; color:#33302a;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(93deg, rgba(0,0,0,.14) 0 2px, transparent 2px 150px),
      linear-gradient(#6d5b43, #57462f); }
  .balcao { max-width:1180px; margin:0 auto; }
  .placa { display:flex; flex-wrap:wrap; gap:10px; align-items:end;
    justify-content:space-between; color:#f7efdc; margin-bottom:6px; }
  h1 { margin:0; font-size:31px; text-shadow:0 2px 3px rgba(0,0,0,.5); }
  h1 .num { color:#f4e3a1; }
  .slogan { margin:3px 0 0; font-style:italic; color:#eadfc6; }
  .aviso { font-family:monospace; font-size:12px; color:#f7efdc;
    border:1.5px dashed #f4e3a1; border-radius:8px; padding:7px 10px; }
  .resumo { font-family:monospace; font-size:12.5px; line-height:1.6;
    background:#fdfcf7; border-radius:4px; padding:10px 14px;
    box-shadow:0 6px 16px rgba(0,0,0,.35); margin:14px 0 20px; }
  .mesa { display:grid; grid-template-columns:minmax(0,1.25fr) minmax(0,1fr);
    gap:26px; align-items:start; }
  @media (max-width:900px){ .mesa{grid-template-columns:1fr;} }
  /* A pilha: vias coloridas deslocadas, carbono escuro entre elas. */
  .pilha { position:relative; height:640px; }
  .folha { position:absolute; width:min(560px, calc(100% - 84px));
    min-height:540px; border-radius:3px; padding:26px 30px 22px 54px;
    box-shadow:0 10px 24px rgba(0,0,0,.4); }
  .folha::before { content:""; position:absolute; left:26px; top:0; bottom:0;
    border-left:2px solid rgba(176,42,38,.45); }
  .furos { position:absolute; left:9px; top:0; bottom:0; width:16px;
    background:radial-gradient(circle at 8px 70px, #57462f 7px, rgba(0,0,0,.25) 8px, transparent 9px),
               radial-gradient(circle at 8px 270px, #57462f 7px, rgba(0,0,0,.25) 8px, transparent 9px),
               radial-gradient(circle at 8px 470px, #57462f 7px, rgba(0,0,0,.25) 8px, transparent 9px);
    background-repeat:no-repeat; }
  .via-azul   { left:78px; top:78px; background:#b9d2e8; transform:rotate(1.1deg); }
  .via-amarela{ left:52px; top:52px; background:#f4e3a1; transform:rotate(.6deg); }
  .via-rosa   { left:26px; top:26px; background:#f3c6cf; transform:rotate(.25deg); }
  .carbono { position:absolute; width:min(560px, calc(100% - 84px));
    min-height:540px; background:#2b2b30; border-radius:3px;
    box-shadow:inset 0 0 40px rgba(0,0,0,.65), 0 6px 14px rgba(0,0,0,.35); }
  .carbono.c1 { left:65px; top:65px; transform:rotate(.85deg); }
  .carbono.c2 { left:39px; top:39px; transform:rotate(.45deg); }
  .carbono.c3 { left:13px; top:13px; transform:rotate(.12deg); }
  .original { left:0; top:0; background:
      repeating-linear-gradient(0deg, transparent 0 33px, rgba(91,132,174,.28) 33px 34px),
      #fdfcf7; }
  .cabecalho-folha { display:flex; justify-content:space-between; gap:8px;
    border-bottom:2.5px solid #33302a; padding-bottom:7px; margin-bottom:8px; }
  .cabecalho-folha strong { letter-spacing:1.5px; font-size:15px; }
  .cabecalho-folha span { font-family:monospace; font-size:11px; color:#6b6557; }
  .campo { margin:13px 0; }
  .campo label { display:block; font-family:monospace; font-size:11px;
    letter-spacing:1px; text-transform:uppercase; color:#6b6557; }
  .campo input { width:100%; border:none; border-bottom:1.5px dotted #8a8271;
    background:transparent; font-family:"Segoe Script", "Comic Sans MS", cursive;
    font-size:21px; color:#24365e; padding:1px 2px; }
  .campo input:focus { outline:2px solid #5b84ae; outline-offset:2px; }
  .espelho { font-family:"Segoe Script", "Comic Sans MS", cursive;
    font-size:21px; min-height:27px; border-bottom:1.5px dotted rgba(51,48,42,.4);
    color:rgba(36,54,94,.72); padding:1px 2px; word-break:break-all; }
  .via-amarela .espelho { color:rgba(36,54,94,.55); }
  .via-azul .espelho { color:rgba(36,54,94,.42); }
  .carimbo { position:absolute; right:34px; bottom:44px; z-index:3;
    font-family:monospace; font-weight:bold; font-size:24px; letter-spacing:2px;
    color:#b02a26; border:3.5px solid #b02a26; border-radius:7px;
    padding:5px 14px; transform:rotate(-9deg) scale(2.4); opacity:0;
    pointer-events:none; }
  .carimbo.bateu { transition:transform .13s ease-in, opacity .13s;
    transform:rotate(-9deg) scale(1); opacity:.88; }
  .carimbo.conflito { color:#8c5a00; border-color:#8c5a00; }
  .carimbo.segurado { color:#6b6557; border-color:#6b6557; }
  .acoes { display:flex; gap:10px; flex-wrap:wrap; margin-top:18px; }
  button.acao { font-family:Georgia,serif; font-size:15px; cursor:pointer;
    border-radius:8px; padding:10px 16px; border:2px solid #33302a;
    background:#fdfcf7; color:#33302a; box-shadow:0 4px 0 #33302a; }
  button.acao:active { transform:translateY(3px); box-shadow:0 1px 0 #33302a; }
  button.acao.principal { background:#b02a26; border-color:#5f130f; color:#fdfcf7;
    box-shadow:0 4px 0 #5f130f; }
  .painel { background:#fdfcf7; border-radius:4px; padding:16px 18px;
    box-shadow:0 10px 24px rgba(0,0,0,.4); margin-bottom:22px; }
  .painel h2 { margin:0 0 10px; font-size:18px; border-bottom:2px solid #33302a;
    padding-bottom:6px; }
  .painel pre { font-family:monospace; font-size:12px; line-height:1.6;
    white-space:pre-wrap; margin:0; max-height:380px; overflow-y:auto; }
  textarea { width:100%; height:300px; background:#fffef9; color:#33302a;
    border:1.5px solid #c9c2b2; border-radius:6px; padding:10px;
    font-family:monospace; font-size:11.5px; }
  .nota { color:#6b6557; font-size:13px; line-height:1.55; }
  code { font-family:monospace; }
</style>
</head>
<body>
<main class="balcao">
  <div class="placa">
    <div>
      <h1><span class="num">ARA 676</span> — Réplica de Dados</h1>
      <p class="slogan">O papel carbono entre sistemas: cada mudança sai em todas as cópias, na ordem.</p>
    </div>
    <div class="aviso">CDC simulado local · 127.0.0.1:6760 · nenhum sistema real conectado</div>
  </div>

  <p class="resumo">Demo conferida — __RESUMO__</p>

  <div class="mesa">
    <section aria-label="Formulário em papel carbono">
      <div class="pilha">
        <div class="folha via-azul"><span class="furos"></span>
          <div class="cabecalho-folha"><strong>4ª VIA</strong><span>arquivo / replay</span></div>
          <div class="campo"><label>seq</label><div class="espelho" data-espelho="seq"></div></div>
          <div class="campo"><label>tabela / chave</label><div class="espelho" data-espelho="tabela"></div></div>
          <div class="campo"><label>operação</label><div class="espelho" data-espelho="operacao"></div></div>
          <div class="campo"><label>anotação</label><div class="espelho" data-espelho="anotacao"></div></div>
        </div>
        <div class="carbono c1" aria-hidden="true"></div>
        <div class="folha via-amarela"><span class="furos"></span>
          <div class="cabecalho-folha"><strong>3ª VIA</strong><span>conferência</span></div>
          <div class="campo"><label>seq</label><div class="espelho" data-espelho="seq"></div></div>
          <div class="campo"><label>tabela / chave</label><div class="espelho" data-espelho="tabela"></div></div>
          <div class="campo"><label>operação</label><div class="espelho" data-espelho="operacao"></div></div>
          <div class="campo"><label>anotação</label><div class="espelho" data-espelho="anotacao"></div></div>
        </div>
        <div class="carbono c2" aria-hidden="true"></div>
        <div class="folha via-rosa"><span class="furos"></span>
          <div class="cabecalho-folha"><strong>2ª VIA</strong><span>réplica (destino)</span></div>
          <div class="campo"><label>seq</label><div class="espelho" data-espelho="seq"></div></div>
          <div class="campo"><label>tabela / chave</label><div class="espelho" data-espelho="tabela"></div></div>
          <div class="campo"><label>operação</label><div class="espelho" data-espelho="operacao"></div></div>
          <div class="campo"><label>anotação</label><div class="espelho" data-espelho="anotacao"></div></div>
        </div>
        <div class="carbono c3" aria-hidden="true"></div>
        <div class="folha original"><span class="furos"></span>
          <div class="cabecalho-folha"><strong>ORIGINAL</strong><span>origem · escreva aqui</span></div>
          <div class="campo"><label for="f-seq">seq</label>
            <input id="f-seq" data-campo="seq" value="1" autocomplete="off"></div>
          <div class="campo"><label for="f-tabela">tabela / chave</label>
            <input id="f-tabela" data-campo="tabela" value="clientes / C-001" autocomplete="off"></div>
          <div class="campo"><label for="f-operacao">operação</label>
            <input id="f-operacao" data-campo="operacao" value="insert" autocomplete="off"></div>
          <div class="campo"><label for="f-anotacao">anotação</label>
            <input id="f-anotacao" data-campo="anotacao" value="digite e veja as cópias…" autocomplete="off"></div>
          <div class="carimbo" id="carimbo">REPLICADO</div>
        </div>
      </div>
      <div class="acoes">
        <button type="button" class="acao principal" id="btn-carimbar">Carimbar a próxima mudança da demo</button>
        <button type="button" class="acao" id="btn-limpar">Folha nova</button>
      </div>
      <p class="nota" id="plaqueta">A escrita da folha branca atravessa o carbono e aparece, cada vez
      mais fraca, nas vias rosa, amarela e azul — como a réplica recebe a mudança da origem.
      Carimbe para percorrer as mudanças reais da demo, na ordem do seq.</p>
    </section>

    <div>
      <section class="painel">
        <h2>Conferência das vias (demo)</h2>
        <pre id="conferencia">__ESTADO__</pre>
      </section>
      <section class="painel">
        <h2>Log de mudanças em JSON</h2>
        <textarea id="json" spellcheck="false" aria-label="Log de mudanças em JSON">__JSON__</textarea>
        <div class="acoes">
          <button type="button" class="acao principal" id="btn-replicar">Replicar este log</button>
        </div>
        <p class="nota">Análise <strong>local</strong> do log que você colar: idempotente por seq,
        ordem respeitada, buraco segura o restante, conflito nunca sobrescreve em silêncio.
        Nenhum banco ou sistema real é conectado. Segredos aparecem mascarados
        (<code>••••9f31</code>).</p>
        <pre id="resultado"></pre>
      </section>
    </div>
  </div>
</main>
<script>
(function(){
  var eventos = __EVENTOS__;
  var indice = 0;
  var carimbo = document.getElementById('carimbo');
  var plaqueta = document.getElementById('plaqueta');
  function espelhar(){
    document.querySelectorAll('[data-campo]').forEach(function(input){
      var campo = input.getAttribute('data-campo');
      document.querySelectorAll('[data-espelho="' + campo + '"]').forEach(function(el){
        el.textContent = input.value;
      });
    });
  }
  document.querySelectorAll('[data-campo]').forEach(function(input){
    input.addEventListener('input', espelhar);
  });
  espelhar();
  function preencher(seq, tabela, operacao, anotacao){
    document.getElementById('f-seq').value = seq;
    document.getElementById('f-tabela').value = tabela;
    document.getElementById('f-operacao').value = operacao;
    document.getElementById('f-anotacao').value = anotacao;
    espelhar();
  }
  document.getElementById('btn-carimbar').addEventListener('click', function(){
    var ev = eventos[indice % eventos.length];
    indice++;
    preencher(ev.seq, ev.tabela + ' / ' + ev.chave, ev.op,
      ev.status === 'REPLICADO' ? 'aplicada na réplica, na ordem do seq' :
      ev.status === 'CONFLITO' ? 'conflito: registrado, sem sobrescrever' :
      'segurada: falta o seq anterior (buraco)');
    carimbo.textContent = ev.status;
    carimbo.className = 'carimbo' +
      (ev.status === 'CONFLITO' ? ' conflito' : ev.status === 'SEGURADO' ? ' segurado' : '');
    void carimbo.offsetWidth; // reinicia a batida do carimbo
    carimbo.classList.add('bateu');
    plaqueta.textContent = 'seq ' + ev.seq + ' · ' + ev.tabela + '/' + ev.chave + ' · ' +
      ev.op + ' → ' + ev.status.toLowerCase() + ' (' + indice + ' de ' + eventos.length +
      ' mudanças únicas da demo; o duplicado do seq 5 nem chega a carimbar de novo).';
  });
  document.getElementById('btn-limpar').addEventListener('click', function(){
    preencher('', '', '', '');
    carimbo.className = 'carimbo';
    plaqueta.textContent = 'Folha nova na pilha: escreva na folha branca e veja o carbono copiar.';
  });
  document.getElementById('btn-replicar').addEventListener('click', function(){
    var resultado = document.getElementById('resultado');
    fetch('/api/replicar', {method:'POST', headers:{'Content-Type':'application/json'},
      body: document.getElementById('json').value}).then(function(r){
        return r.json().then(function(j){ return {status:r.status, corpo:j}; });
      }).then(function(res){
        if(res.status !== 200){
          resultado.textContent = 'Carimbo recusado: ' + (res.corpo.erro || res.status);
          return;
        }
        var r = res.corpo;
        resultado.textContent =
          r.recebidos + ' recebidos · ' + r.aplicados + ' aplicados · ' +
          r.duplicados_ignorados + ' duplicados ignorados · ' +
          r.fora_de_ordem_reordenados + ' fora de ordem reordenados\n' +
          'buracos: ' + (r.buracos.join(', ') || 'nenhum') +
          ' · segurados: ' + (r.segurados_apos_buraco.join(', ') || 'nenhum') + '\n' +
          'conflitos: ' + r.conflitos.length +
          r.conflitos.map(function(c){ return '\n  seq ' + c.seq + ' ' + c.tabela + '/' +
            c.chave + ' — ' + c.tipo; }).join('') + '\n' +
          'atraso médio ' + r.atraso_replicacao.media_ms + ' ms · p95 ' +
          r.atraso_replicacao.p95_ms + ' ms · máx ' + r.atraso_replicacao.maximo_ms + ' ms\n' +
          'estado final: ' + r.total_registros + ' registros em ' +
          Object.keys(r.estado_final).length + ' tabelas';
      }).catch(function(e){
        resultado.textContent = 'Falha ao falar com o balcão local: ' + e;
      });
  });
})();
</script>
</body>
</html>
`
