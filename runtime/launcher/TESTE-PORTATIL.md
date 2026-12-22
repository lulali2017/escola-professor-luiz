# RENASCE Portable — roteiro Alpha 01

Protótipo experimental do inicializador, não um sistema operacional completo.

## Preparação
- Use o computador pessoal, uma pasta nova e sem dados importantes.
- Obtenha os executáveis somente da execução oficial do GitHub Actions.
- Confira SHA256SUMS.txt; no Windows use Get-FileHash no PowerShell.
- Para o pacote RENASCE-Portable-Alpha01-Windows-x64, extraia todo o ZIP em uma pasta nova e execute renasce.exe na raiz, mantendo runtime e renasce ao lado.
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
