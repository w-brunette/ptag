# PTAG — visão de arquitetura

**Decisão recomendada** — Manter o monólito modular em Go com PostgreSQL e aplicar DDD nas regras que precisam valer em todos os fluxos. A estrutura atual é adequada ao porte do PTAG. Os handlers consomem os serviços públicos de cada módulo. O terminal de gestão de planos ainda tem um fluxo independente.

## Como o sistema está organizado

| Área | Responsabilidade atual |
| --- | --- |
| [Inicialização](../src/cmd/ptag/main.go) e [web](../src/internal/web) | Montagem dos serviços, [handlers HTTP](../src/internal/web/handlers), [modelos de apresentação](../src/internal/web/views) e [renderização do HTML](../src/internal/web/renderer.go). |
| [Tags](../src/tags) | Perfis, revisões, visibilidade, leituras, mensagens e empréstimos. É o módulo com separação mais clara entre domínio, aplicação e persistência. |
| [Acesso](../src/internal/access) | Identidade, sessões, acesso como cliente e entrega de avisos. Durante a confirmação do login, solicita a emissão à API de tags na mesma transação. |
| [Administração](../src/internal/admin) e [Pix](../src/internal/pix) | O pacote administrativo coordena planos, testes, pedidos e recebimentos. O pacote Pix gera os dados de cobrança. |

## O que protege as regras hoje

- **Encapsulamento.** O Go restringe os imports de `src/tags/internal`. O [domínio](../src/tags/internal/domain) usa só a biblioteca padrão. A [aplicação](../src/tags/internal/application) depende de interfaces de repositório. Echo e GORM ficam fora dessas duas camadas.
- **Leitura pública.** O [caso de uso de leitura](../src/tags/internal/application/read.go) consulta `UnavailableAt` e `PublicFields`. A decisão de exibir o perfil e seus campos pode ser testada sem servidor ou banco.
- **Concorrência.** A [retirada](../src/tags/internal/infrastructure/postgres/loans.go) confere titular, plano e última movimentação dentro da transação. Um [índice único parcial](../migrations/000001_initial.up.sql) impede duas retiradas abertas para a mesma tag. A [confirmação do Pix](../src/internal/admin/subscription.go) vincula pagamento, renovação e pedido na mesma transação. Preserve essas garantias no banco.

## Contratos entre módulos

- **HTTP.** Os handlers nunca acessam a infraestrutura. A web depende dos contratos de [acesso](../src/internal/access/api/api.go), [administração](../src/internal/admin/api/api.go) e [tags](../src/tags/api/api.go). A [inicialização](../src/cmd/ptag/main.go) injeta implementações desses contratos e das interfaces de Pix e documentos. A web traduz requisições e monta respostas.
- **Tags.** Os modelos públicos pertencem ao contrato. O [serviço](../src/tags/tags.go) converte os dados internos. `Publish`, `Move`, `Contact` e `IssueQR` validam as alterações antes da gravação. `Details` permite ao titular editar campos privados. `Snapshot` devolve somente os campos públicos da revisão histórica.
- **Pagamentos.** O painel envia `PaymentInput` ou `PixConfirmation`. O [domínio administrativo](../src/internal/admin/internal/domain/payment.go) valida valor, referência, meio e data de recebimento em horário de Brasília. O Go impede que a web importe esse pacote.

## Repositórios

Os serviços recebem interfaces específicas para as operações de que precisam. [Acesso](../src/internal/access/internal/repository/repository.go) separa links, sessões e notificações. [Administração](../src/internal/admin/internal/repository/repository.go) separa consultas, pedidos, pagamentos, testes e operação pelo terminal. [Tags](../src/tags/internal/application/manage.go) mantém seus contratos na camada de aplicação.

As implementações de cada módulo ficam em `internal/infrastructure/postgres`. Os casos de uso de login e Pix coordenam várias gravações por uma interface transacional. Se uma delas falhar, o repositório desfaz a operação inteira.

O [comando de plano](../src/cmd/plano/main.go) usa um repositório específico e a mesma validação de vigência do painel. Ele mantém o comportamento anterior, sem auditoria do painel nem avisos por e-mail.

## Como decidir onde colocar código novo

Para uma nova regra de devolução, faça a web interpretar o formulário, a aplicação coordenar a operação e o domínio decidir se a transição é válida com base no estado carregado. O repositório deve carregar esse estado sob bloqueio e persistir a decisão na mesma transação. Mantenha o SQL de relatórios no módulo responsável pelos dados. O handler recebe o resultado pelo contrato. O [teste de arquitetura](../src/internal/web/boundary_test.go) verifica os imports da web e das três APIs. Os testes de integração podem montar os adaptadores reais.

Use testes unitários para decisões de negócio e [testes com PostgreSQL isolado](validacao.md) para autorização, concorrência e transações. Consulte os [fluxos técnicos](arquitetura.md) para detalhes de implementação.
