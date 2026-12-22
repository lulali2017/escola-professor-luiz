# RENASCE Portable — manual de utilização Alpha 02/03

Protótipo experimental do inicializador, não um sistema operacional completo.

## Preparação
- Use o computador pessoal, uma pasta nova e sem dados importantes.
- Obtenha os executáveis somente da execução oficial do GitHub Actions.
- Confira SHA256SUMS.txt; no Windows use Get-FileHash no PowerShell.
- Para o pacote portátil Windows-x64, extraia todo o ZIP em uma pasta nova e execute renasce.exe na raiz, mantendo runtime e renasce ao lado.
- Se baixou somente os executáveis avulsos, extraia também a branch integracao-renasce em uma pasta separada e copie o executável correspondente para runtime/launcher dessa cópia.
- Não execute como administrador. Não desative antivírus nem contorne bloqueios.

## Testes
1. Abra o inicializador. Registre erros e tempo até abrir a central.
2. Confira sistema, arquitetura e núcleos apresentados.
3. Abra a recepção da escola e teste navegação, áudio e exercícios disponíveis.
4. Feche pelo terminal conforme instruções do inicializador.
5. Confira se a porta local 8765 foi liberada.
6. Repita sem internet, registrando recursos indisponíveis.
7. No Gerenciador de Tarefas registre RAM e CPU do inicializador e do navegador separadamente.

## Central e configurações
- Abra http://127.0.0.1:8765/runtime/index.html se a abertura automática falhar.
- Smart Setup: confira o diagnóstico e selecione Auto, Lite, Full ou Plus; reavalie para atualizar a recomendação. O perfil não inicia uma VM.
- Monitoramento: habilite apenas quando precisar acompanhar a memória do hospedeiro.
- ECO: reduz efeitos visuais e frequência de atualização; não limita fisicamente a RAM.
- Escola: abra a recepção, escolha a sala e teste exercícios. Dados do navegador podem permanecer no perfil do navegador hospedeiro; não suponha que acompanham o pendrive.
- Encerre pelo Enter ou Ctrl+C no terminal. Fechar a aba não encerra necessariamente o servidor.

## Solução de problemas
- Porta ocupada: encerre a sessão RENASCE anterior; não finalize processos desconhecidos.
- Arquivos ausentes: extraia novamente o ZIP completo, sem separar o executável das pastas.
- Bloqueio de segurança: interrompa o teste e verifique a origem e o hash; não desative proteções.
- Áudio ou microfone: confira as permissões do navegador; não conceda permissões desnecessárias.
- Offline: registre quais recursos falham, sem presumir que todo conteúdo externo está incluído.

## Registro
Sistema/arquitetura:
RAM total:
Processador:
Tempo de abertura:
RAM inicializador:
RAM navegador:
CPU em repouso:
Erros:
Recursos offline:

## Limitações
Ainda utiliza navegador hospedeiro na ausência do motor próprio. QEMU e imagem do OS não estão incluídos. Não há instalação nativa, alteração de partições ou garantia de compatibilidade com Windows antigos. Não utilize arquivos pessoais no protótipo.
