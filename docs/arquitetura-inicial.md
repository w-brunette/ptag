# PTAG — visão de arquitetura

**Decisão recomendada** — Manter o monólito modular em Go com PostgreSQL e aplicar DDD nas regras que precisam valer em todos os fluxos. A estrutura atual é adequada ao porte do PTAG. O domínio de tags está parcialmente protegido. A prioridade é garantir que cada alteração passe pelas mesmas validações, seja iniciada pelo site, pelo painel ou pelo terminal.

## Como o sistema está organizado

| Área | Responsabilidade atual |
| --- | --- |
| [Inicialização](../src/cmd/ptag/main.go) e [web](../src/internal/web) | Montagem dos serviços, HTTP, sessão, formulários e HTML. |
| [Tags](../src/tags) | Perfis, revisões, visibilidade, leituras, mensagens e empréstimos. É o módulo com separação mais clara entre domínio, aplicação e persistência. |
| [Acesso](../src/internal/access) | Identidade, sessões, acesso como cliente e entrega de avisos. Também emite tags durante a confirmação do login. |
| [Administração](../src/internal/admin) e [Pix](../src/internal/pix) | O pacote administrativo coordena planos, testes, pedidos e recebimentos. O pacote Pix gera os dados de cobrança. |

## O que protege as regras hoje

- **Encapsulamento.** O Go restringe os imports de `src/tags/internal`. O [domínio](../src/tags/internal/domain) usa só a biblioteca padrão. A [aplicação](../src/tags/internal/application) depende de interfaces de repositório. Echo e GORM ficam fora dessas duas camadas.
- **Leitura pública.** O [caso de uso de leitura](../src/tags/internal/application/read.go) consulta `UnavailableAt` e `PublicFields`. A decisão de exibir o perfil e seus campos pode ser testada sem servidor ou banco.
- **Concorrência.** A [retirada](../src/tags/internal/infrastructure/postgres/loans.go) confere titular, plano e última movimentação dentro da transação. Um [índice único parcial](../migrations/000001_initial.up.sql) impede duas retiradas abertas para a mesma tag. A [confirmação do Pix](../src/internal/admin/subscription.go) vincula pagamento, renovação e pedido na mesma transação. Preserve essas garantias no banco.

## Onde melhorar, em ordem

1. **Fechar a interface de escrita de tags.** Em [Manager](../src/tags/internal/application/manage.go), a interface `OwnerRepository` está embutida. Assim, código Go que recebe o serviço pode chamar `Save` sem passar por `Publish` e pela validação do perfil. O mesmo vale para `ApplyMovement` e `SaveMessage`. Os handlers examinados usam os casos de uso corretos. O risco é um novo caminho interno ignorar as regras. Use um campo privado, exponha operações explícitas e teste que entradas inválidas nunca chegam ao repositório.
2. **Unificar mudanças de vigência.** O [comando de plano](../src/cmd/plano/main.go) atualiza `personal_until` diretamente, sem a auditoria do [painel](../src/internal/admin/store.go). Compartilhe um caso de uso que registre origem, responsável e vigência anterior e nova. Mantenha avisos opcionais e preserve a transação do Pix. Teste que uma falha na auditoria também desfaz a mudança.
3. **Dar à emissão de tags um único responsável.** A [confirmação do login](../src/internal/access/access.go) insere tags diretamente e a [área do cliente](../src/tags/internal/infrastructure/postgres/manage.go) usa outro caminho. Centralize as regras de emissão em tags, mantendo a transação do login e a proteção contra reenvio do formulário. Teste os dois caminhos com o mesmo conjunto de modelos válidos.

## Como decidir onde colocar código novo

Para uma nova regra de devolução, faça a web interpretar o formulário, a aplicação coordenar a operação e o domínio decidir se a transição é válida com base no estado carregado. O repositório deve carregar esse estado sob bloqueio e persistir a decisão na mesma transação. Consultas de relatório podem continuar em SQL direto para leitura.

Use testes unitários para decisões de negócio e [testes com PostgreSQL isolado](validacao.md) para autorização, concorrência e transações. Consulte os [fluxos técnicos](arquitetura.md) para detalhes de implementação.
