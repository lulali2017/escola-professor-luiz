# RENASCE — preparação para instalação nativa

Estado: planejamento. Nenhuma operação de particionamento implementada.

## Portões obrigatórios

1. Recuperar imagem inicializável e verificar assinatura e hash.
2. Testar boot em QEMU com BIOS e UEFI, em imagens descartáveis.
3. Testar mídia removível em modo live, sem montar discos internos para escrita.
4. Inventariar discos, partições, firmware, criptografia e sistemas existentes em modo somente leitura. Não inferir compatibilidade apenas pelo nome do sistema.
5. Verificar backup externo recuperável, mídia de recuperação e alimentação estável.
6. Apresentar plano explícito de alterações, identificadores dos discos, espaço e riscos. Exigir confirmação separada antes de qualquer escrita.
7. Validar instalação paralela em discos virtuais descartáveis antes de testar hardware dedicado.
8. Instalação substitutiva somente com autorização explícita e backup verificado.

## Restrições

- Nunca redimensionar, formatar ou selecionar automaticamente um disco físico.
- Não desativar Secure Boot, BitLocker ou outras proteções automaticamente.
- Não prometer rollback de particionamento; recuperação pode exigir restauração integral.
- Manter dados pessoais fora dos pacotes de distribuição.
- Metas Lite, Full e Plus exigem testes de boot, drivers e memória em hardware real.

O launcher portátil atual não é um instalador de sistema operacional.
