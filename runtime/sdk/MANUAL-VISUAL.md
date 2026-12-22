# RENASCE Studio — manual visual inicial

Este roteiro descreve o editor visual pretendido, inspirado em UserForms e blocos. O editor original ainda precisa ser recuperado e integrado; os passos abaixo são especificação de uso e critérios de aceitação, não instruções de uma interface já entregue.

## 1. Projeto
Novo projeto: informe nome, identificador e versão. Crie uma página inicial. Salve o projeto editável separadamente do aplicativo exportado.

## 2. Componentes
Arraste rótulo, campo de texto, botão, seleção, caixa de marcação, imagem e painel para a página. Selecione um componente para editar nome único, texto, largura, altura, posição, cor, fonte, visibilidade e ordem de tabulação. Prefira layout responsivo a coordenadas fixas.

## 3. Eventos e blocos
Selecione um botão e configure o evento Clique. Blocos previstos: ler campo, definir variável, converter número, calcular, condição, repetir, mostrar mensagem, alterar texto, navegar, salvar dados. Valide entradas antes de calcular. Não execute código arbitrário vindo de projetos importados.

## 4. Exercício calculadora
Crie campos A e B, seleção de operação, botão Calcular e rótulo Resultado. No clique: ler A e B; validar números; escolher operação; se divisão e B=0, mostrar erro; senão calcular e atualizar Resultado. Teste 10+5=15, 10/0=erro, campo vazio=erro.

## 5. Formulários interligados
Crie Inicio, Cadastro e Ajuda. Em cada botão, escolha Navegar e a página de destino. Teste retorno e preservação dos dados. Janela única é o padrão proposto; janela nativa separada e sempre por cima dependem do motor.

## 6. Arquivos
THIS.FOLDER é uma API nativa planejada. Escolher pasta, criar pasta e gravar arquivo devem exigir autorização e impedir saída do diretório permitido. No navegador, use importação e exportação de arquivos escolhidos pelo usuário.

## 7. Código opcional
O editor deverá permitir visualizar HTML/CSS/JS gerados e acrescentar código em áreas próprias sem perder alterações na regeneração. A sincronização bidirecional ainda não está implementada. Consulte MANUAL-CODIGO.md.

## 8. Exportação
O módulo studio-export.js prepara páginas HTML e manifesto RNA em memória; não gera ZIP sozinho. A interface de exportação, empacotamento, importação e instalação precisa ser integrada. Preserve o projeto original e não sobrescreva versões sem confirmação.

## 9. Critérios de aceitação
- Criar e reabrir projeto sem perder componentes.
- Arrastar, redimensionar, editar propriedades e desfazer.
- Criar três páginas e navegar entre elas.
- Executar calculadora com entradas válidas e inválidas.
- Exportar e importar sem duplicar projetos.
- Funcionar offline e em telas pequenas.
- Preservar código personalizado.
- Testar pacote em Windows, Linux e macOS antes de declarar compatibilidade.

Este manual será revisado após recuperação e teste do editor real.
