# Especificação de uso de contexto e testes

O objetivo é reduzir o consumo de tokens e o tempo de execução sem comprometer a qualidade do PTAG.

## Escolha da validação

Escolha a menor verificação que cubra o comportamento alterado. Se a mudança combinar várias categorias, considere o risco mais alto.

| Mudança | Validação esperada |
| --- | --- |
| Documentação ou texto | Revisar o trecho alterado e conferir os links relevantes. |
| Apresentação visual | Revisar os templates e estilos afetados, incluindo as regras responsivas. Recompilar os estilos se necessário. Executar testes em navegador ou gerar capturas de tela apenas quando solicitado. |
| Lógica de escopo limitado | Executar apenas os testes do comportamento afetado. Para corrigir um defeito, verificar que o cenário original passou a funcionar. |
| Pagamentos, permissões, autenticação, segurança ou banco de dados | Executar a suíte completa, incluindo os testes de integração pertinentes em banco isolado. |
| Deploy | Antes de publicar, validar o build, executar a suíte completa e rodar `go vet ./...`. Após a publicação, verificar a resposta da aplicação. |

Se uma falha indicar impacto em outra área, amplie a validação para cobrir esse risco. Reaproveite resultados da mesma versão e ambiente quando ainda forem válidos. Evite repetir a suíte a cada edição intermediária.

## Uso de contexto e comunicação

- Localize os arquivos relevantes com buscas específicas e leia apenas os trechos necessários. Releia quando houver mudanças ou dúvidas.
- Evite comandos redundantes. Resuma saídas longas e preserve os detalhes necessários para diagnosticar falhas.
- Mantenha as atualizações breves. Priorize descobertas, bloqueios e decisões que afetem o resultado.
- Ao concluir, informe o que mudou, o que foi verificado e eventuais pendências. Diferencie validação local de publicação em produção.
