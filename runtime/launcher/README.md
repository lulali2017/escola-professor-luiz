# RENASCE Launcher 0.2 — código-fonte experimental
Servidor HTTP local compilável em Go sem dependências externas. Porta fixa 8765 para manter a origem dos dados do navegador. Não solicita privilégios administrativos. Abre o navegador do hospedeiro; não inclui motor gráfico próprio. Encerra servidor com Enter ou Ctrl+C, não encerra o navegador do usuário.

## Compilação (somente desenvolvedores)
Na pasta runtime/launcher, com Go instalado, execute go build -o ../../RENASCE.exe . no Windows. Para Linux/macOS compile com GOOS e GOARCH adequados e coloque o binário na raiz do pacote. Distribua o binário junto com a escola e runtime; o usuário final não precisa de Go. Binários ainda não gerados nem testados. Não distribuir arquivos privados dentro da raiz servida. O servidor limita extensões e não lista diretórios; ainda requer revisão de segurança antes da distribuição.
