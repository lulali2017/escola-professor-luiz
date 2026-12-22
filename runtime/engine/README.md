# RENASCE Engine — contrato 0.3
O launcher procura runtime/engine/<GOOS>-<GOARCH>/renasce-engine (com .exe no Windows). O executável recebe como primeiro argumento a URL local da central. Se não existir, abre o navegador hospedeiro. Nenhum motor gráfico binário está incluído ainda.

O endpoint GET /runtime/host.json fornece OS, arquitetura, núcleos lógicos e presença do executável. Presença não comprova funcionamento.

Próxima implementação: selecionar motor gráfico redistribuível, verificar licenças e compatibilidade, compilar e testar por plataforma. Não exigir instalação do usuário final. Armazenamento em pasta portátil exige API local autenticada e restrita; não disponibilizar arquivos pessoais por HTTP público. O navegador atual mantém dados por origem. Não considerar metas de memória validadas.
