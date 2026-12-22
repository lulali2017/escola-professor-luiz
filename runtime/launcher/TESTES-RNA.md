# Testes RNA — etapa 17
Go 1.23.2, Linux amd64. Teste isolado de cópias locais do validador e testes, reproduzidas do código recuperado do GitHub.
Comando: GO111MODULE=off go test -v
Resultado: PASS, 9/9 subtestes, 0.004s reportados pelo Go.
Casos: valid, missing_entry, traversal, absolute, reserved, duplicate, nested, collision, missing_manifest.
Não representa compilação do launcher completo, auditoria de segurança, testes de limites ou validação em Windows/macOS. Importador e motor nativo pendentes.
