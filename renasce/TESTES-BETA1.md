# Escola Professor Luiz — RENASCE Music AI Beta 1 (candidata)

Versão experimental. Não substituir a escola publicada antes da aprovação.

## Como testar
Baixe a ramificação integracao-renasce pelo GitHub (Code > Download ZIP), extraia a pasta e abra um terminal nela. Se Python 3 estiver instalado, execute `python -m http.server 8765 --bind 127.0.0.1` e abra http://127.0.0.1:8765/renasce/reception.html no navegador. Para encerrar, Ctrl+C no terminal. Não é necessário instalar dependências Python. O servidor é apenas local. A abertura direta de HTML pode limitar microfone, worker e cache offline.

## Roteiro
1. Abra a recepção e cada sala; verifique console do navegador (F12).
2. Na central RENASCE, use Exemplo original e Gerar materiais. Confira partitura, tablatura e cifras.
3. Teste reprodução, pausa/parada, metrônomo, volume e treino dos primeiros ataques.
4. Teste professor demonstrativo, dedilhado e arranjo artístico.
5. Salve uma música de teste e reabra após atualizar a página.
6. Exporte backup e recupere a música em perfil de navegador separado. Não use dados importantes inicialmente.
7. Teste microfone somente com autorização e áudio próprio.
8. Execute Desempenho do equipamento > Diagnóstico e manutenção > Verificar escola. Exporte o relatório.
9. Teste campus original, seleção de cópia offline e acesso sem internet. A disponibilidade depende do registro do service worker.

## Limitações conhecidas
Sem validação completa no navegador; reconhecimento polifônico experimental; biblioteca local por origem do navegador; backups textuais e de áudio separados; versão portátil autônoma ainda não empacotada. Metas de RAM não comprovadas. Não enviar gravações privadas em relatórios.

## Relato de problema
Equipamento, sistema, navegador, perfil de desempenho, passos, resultado esperado, resultado observado, mensagem de erro e relatório de diagnóstico. Não inclua dados pessoais.
