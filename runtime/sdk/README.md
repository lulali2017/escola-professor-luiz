# RENASCE SDK 0.1
SDK JavaScript experimental. Inclua /runtime/sdk/renasce.js em páginas servidas pelo launcher. A ponte de armazenamento ainda não está registrada no servidor e não existe entrega de token de sessão ao aplicativo. Não coloque tokens em arquivos, URLs ou logs.

## API
RENASCE.system.info(): informações do hospedeiro.
RENASCE.connect(token): configura sessão local em memória.
RENASCE.disconnect(): descarta sessão.
RENASCE.storage.read(key): lê JSON.
RENASCE.storage.write(key,data): grava JSON.

O armazenamento está restrito à escola; não há isolamento multiaplicativo implementado. Não usar dados reais antes dos testes. As futuras APIs files, audio, graphics, apps e permissions ainda não existem.

## Editor visual
Cada bloco deve mapear para uma chamada explícita do SDK, com parâmetros validados e tratamento de erros. Formulários independentes poderão compartilhar estado e navegar entre páginas. Não executar código de terceiros com permissões da escola. Caminhos THIS.DATA e THIS.APP são planejados, não disponíveis.
