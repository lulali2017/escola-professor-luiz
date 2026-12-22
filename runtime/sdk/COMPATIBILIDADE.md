# Compatibilidade inicial
O adaptador compat.js usa a API renasce já presente no iframe isolado da prévia Alpha01. Carregar somente depois da instalação da ponte legada. Não injeta tokens nem concede permissões.
RENASCECompat.files.createFolder -> renasce.pasta.criar
RENASCECompat.files.list -> renasce.pasta.listar
RENASCECompat.files.read -> renasce.arquivo.ler
RENASCECompat.files.createText -> renasce.arquivo.salvar
RENASCECompat.system.info -> renasce.hardware.informacoes
createText não promete sobrescrever arquivos existentes. Não confundir com storage.write.
Janela sempre por cima permanece indisponível. O adaptador não modifica o objeto RENASCE existente. Integração e testes no Alpha035 pendentes.
