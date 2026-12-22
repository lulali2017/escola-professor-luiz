# RENASCE RNA — proposta de pacote v1
Não substitui o formato RNA legado até inspecionar Alpha035.
Novo formato candidato: ZIP com extensão .rna, manifest.json na raiz conforme app.schema.json, index.html ou entry declarado, recursos locais. Dados pessoais e backups ficam fora do pacote de distribuição.
## Importação
1. Detectar formato por conteúdo, não extensão. Formato legado desconhecido: não modificar, solicitar adaptador.
2. Validar manifesto, versão e entry. Rejeitar arquivos absolutos, segmentos . e .., barras invertidas, nomes reservados Windows, links simbólicos, colisões de nomes sem distinção de caixa e nomes Unicode ambíguos.
3. Limites iniciais propostos: 1000 entradas, 64 MiB compactados, 128 MiB efetivamente descompactados, 32 MiB por arquivo. Aplicar durante leitura, não confiar em metadados ZIP. Rejeitar arquivos criptografados e pacotes aninhados.
4. Extrair em área temporária privada, sem executar código. Validar todos os arquivos e entry antes de registrar.
5. Identidade: id + versão + SHA-256 do pacote. Mesmo hash: ignorar duplicata. Mesmo id e versão com hash diferente: conflito, não sobrescrever. Nova versão: pedir confirmação e preservar dados; downgrade requer confirmação.
6. Permissões solicitadas nunca equivalem a permissões concedidas. Importar não executa aplicativo. Não conceder privilégios a páginas externas.
7. Registrar atomicamente; em falha remover temporários, manter instalação anterior. Não executar binários ou scripts de instalação do pacote.
## Estado
Especificação experimental, sem importador implementado. Compatibilidade com RNA legado, limites e testes de segurança pendentes.
