# RENASCE Studio — programação com código

Manual inicial para aplicações web portáteis. Os exemplos funcionam em navegadores modernos; integração nativa depende do motor RENASCE e das permissões implementadas.

## 1. Estrutura
Crie index.html, ajuda.html, estilo.css e app.js na mesma pasta. Use caminhos relativos, nunca C:\\ ou caminhos absolutos do computador.

## 2. HTML
```html
<!doctype html>
<html lang="pt-BR">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Meu aplicativo</title>
<link rel="stylesheet" href="estilo.css">
<main>
<h1>Cadastro</h1>
<form id="cadastro">
<label for="nome">Nome</label>
<input id="nome" required maxlength="100">
<button>Salvar</button>
</form>
<p id="resultado" role="status"></p>
<a href="ajuda.html">Ajuda</a>
</main>
<script src="app.js" defer></script>
</html>
```

## 3. CSS
```css
* { box-sizing: border-box; }
body { font: 1rem system-ui; margin: 0; }
main { max-width: 40rem; margin: auto; padding: 1rem; }
input, button { font: inherit; padding: .6rem; max-width: 100%; }
button:focus-visible { outline: 3px solid #176b42; }
@media (max-width: 480px) { input, button { width: 100%; } }
@media (prefers-reduced-motion: reduce) { * { animation: none !important; } }
```

## 4. JavaScript
```js
const form = document.querySelector('#cadastro');
form.addEventListener('submit', event => {
  event.preventDefault();
  const nome = document.querySelector('#nome').value.trim();
  if (!nome) return;
  try {
    localStorage.setItem('meu-app.nome', nome);
    document.querySelector('#resultado').textContent = 'Salvo: ' + nome;
  } catch {
    document.querySelector('#resultado').textContent = 'Armazenamento indisponível.';
  }
});
```
Use const para referências fixas, let para variáveis, funções para reutilizar lógica, if para decisões, for/of para percorrer coleções, try/catch para falhas. Use textContent para dados não confiáveis, nunca innerHTML.

## 5. Formulários e páginas
Use links relativos ou location.assign('ajuda.html') para navegar na mesma janela. Crie uma página de ajuda com link de retorno. Use dialog para janelas modais internas. Uma janela nativa sempre por cima depende do motor, não de CSS.

## 6. Arquivos e portabilidade
new URL('./', document.baseURI) identifica a base URL, não concede acesso ao disco. O equivalente a THIS.FOLDER no sistema de arquivos exige ponte nativa autorizada. localStorage pertence ao perfil/origem do navegador, não necessariamente ao pendrive. Para exportar dados use Blob e link download; para importar use input type=file, valide tamanho e JSON antes de alterar dados.

## 7. SDK
Consulte README.md, COMPATIBILIDADE.md e package-v1.md nesta pasta. Não suponha que uma API esteja disponível: detecte capacidades, trate erros e ofereça alternativa web. Não conceda permissões automaticamente. O formato RNA experimental não é um instalador nativo.

## 8. Testes
Teste teclado, telas pequenas, modo offline, dados inválidos, falha de armazenamento e navegação. Evite CDN, bibliotecas pesadas e dependências de caminhos absolutos. Use ferramentas de desenvolvimento do navegador para console e rede. Teste em cada plataforma pretendida.

## 9. Exercícios
1. Crie uma calculadora com dois campos numéricos e operações básicas, tratando divisão por zero.
2. Crie três páginas interligadas.
3. Crie cadastro com exportação e importação JSON.
4. Adicione pesquisa, validação e tema escuro.
5. Prepare um manifesto RNA seguindo app.schema.json.

Este é um manual inicial, não uma referência completa da linguagem nem comprovação de integração do editor visual.
