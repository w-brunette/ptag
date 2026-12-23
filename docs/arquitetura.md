# Arquitetura da PTAG

O PTAG usa um monólito modular, com um processo web em Go e um banco PostgreSQL. Pet, produto e objeto pessoal são modelos de perfil do módulo de tags. A [visão de arquitetura](arquitetura-inicial.md) resume a avaliação do domínio e as prioridades de manutenção.

## Limites de código

| Pacote | Responsabilidade |
| --- | --- |
| `src/cmd/ptag` | Ler a configuração, abrir o banco, montar as dependências e iniciar ou encerrar o Echo. |
| `src/internal/web` | Adaptar HTTP para os casos de uso e renderizar HTML completo ou fragmentos HTMX. |
| `src/tags` | Expor a consulta pública e as operações do titular para o restante do monólito. |
| `src/tags/internal/domain` | Decidir disponibilidade e visibilidade em Go puro. |
| `src/tags/internal/application` | Coordenar a leitura, definir a interface do repositório e retornar a projeção pública. |
| `src/tags/internal/infrastructure/postgres` | Implementar o repositório com GORM e PostgreSQL. |

O diretório `src/tags/internal` restringe os imports dos pacotes internos de tags ao próprio módulo, inclusive dentro do monólito. O domínio independe do Echo e do GORM. A aplicação recebe o repositório por injeção de dependência. O pacote `tags` monta a implementação concreta.

## Consulta pública

1. `GET /t/:id` recebe o UUID público, distinto da chave interna da tag.
2. A aplicação consulta o estado da tag. O domínio verifica pausa, publicação e validade.
3. A aplicação carrega a revisão selecionada por número e inclui apenas os campos públicos na resposta. Somente com assinatura ou teste ativo, o repositório grava a leitura com esse mesmo número. A consulta inicial verifica a vigência para evitar abrir uma transação de escrita no plano gratuito. A inserção confere novamente a vigência. Se o registro falhar, a requisição falha.
4. Uma tag conhecida indisponível registra a tentativa sem revisão e com motivo privado apenas durante a vigência do Proteção. Uma tag inexistente não gera leitura. Ambas recebem a mesma página neutra.
5. O Echo entrega HTML com cache desativado. Uma leitura representa uma solicitação ao servidor, inclusive recarregamentos ou acessos automáticos. Não comprova leitura física nem visualização humana.

## Persistência

A CLI golang-migrate cria o esquema com `migrations/000001_initial.up.sql`. Cada alteração recebe uma nova versão sequencial. O GORM fica responsável pelo acesso aos dados. O processo web não altera tabelas na inicialização. Cada revisão guarda uma descrição e uma lista JSONB de campos com `label`, `kind`, `value` e `public`. Os tipos iniciais são `text`, `phone` e `url`. Chaves estrangeiras compostas impedem associar a revisão de outra tag ao perfil atual ou a uma leitura.

A publicação bloqueia a linha da tag, confere o proprietário e a revisão de origem, insere a nova revisão e atualiza a referência na mesma transação. A imagem é armazenada na revisão em PostgreSQL. No plano Proteção, o histórico mostra as 50 leituras mais recentes de cada tag por mês civil em UTC, com até 100 registros na tela. O painel aplica o mesmo limite mensal antes de somar as leituras por região e por conta. O vencimento interrompe novas gravações e preserva o histórico anterior. Com o plano ativo, o titular pode visualizar os campos públicos da revisão original.

## Fluxo digital

O pacote `internal/access` usa links de 15 minutos e sessões de 24 horas. Somente os hashes ficam no banco. A confirmação por POST consome o link, cria a sessão e emite uma tag quando há modelo selecionado. A recuperação não emite tags. O PNG contém apenas o endereço público formado por `PUBLIC_URL` e o identificador público da tag.

No piloto, as consultas e edições digitais ficam liberadas sem Pix. O formulário autenticado usa Fetch API com dados multipart. O editor de demonstração continua sem persistência.

## Retiradas

O esquema inicial inclui a opção por tag e a tabela `tag_loans`. Cada linha representa uma retirada e sua eventual devolução. O índice único parcial impede duas retiradas abertas da mesma tag. A transação verifica o titular e a vigência do plano Proteção, bloqueia a tag e compara a última movimentação com a versão do formulário. O QR Code não carrega dados de movimentação. O cookie temporário `ptag_loan` guarda apenas o identificador público para voltar ao item após o login. A autorização é conferida de novo em cada requisição.

## Mensagens e avisos

O esquema inicial inclui vigência por conta, preferências por tag, mensagens e uma fila de e-mails. O operador gerencia a vigência com `src/cmd/plano`. A leitura autorizada expõe o identificador aleatório daquela leitura para o formulário por 30 minutos. O servidor confere a tag, a validade, as preferências e o saldo novamente no envio. A transação bloqueia a tag para serializar a contagem mensal e vincula cada mensagem a uma única leitura.

O servidor grava o aviso na mesma transação da leitura ou mensagem. O consumidor usa `SKIP LOCKED` e libera a conexão antes de chamar o provedor. Há até cinco tentativas em 24 horas. Uma interrupção após o envio e antes da confirmação no banco pode duplicar um aviso. Os registros não têm expurgo automático. O histórico mostra as 100 mensagens mais recentes. O visitante só compartilha coordenadas ao optar pelo envio.

## Interface

HTML renderizado por Go e Bootstrap 5 compilado com Sass. Apenas os estilos básicos e botões foram importados. A troca dos exemplos usa HTMX com links que também funcionam sem JavaScript. Usar JavaScript puro e Fetch API para interações que precisem tratar dados no navegador. Evitar duplicar chamadas que o HTMX já atende. Alpine.js fica reservado para casos que exijam estado local mais complexo.

## Pendências

As etiquetas NFC continuam previstas para uma etapa futura. A [política de retenção](../src/internal/web/retention.html) está publicada na aplicação. O cancelamento e o expurgo previstos ainda dependem de automação.

## Administração

As rotas de `/admin` usam a sessão da conta e comparam o e-mail do titular no banco com `ADMIN_EMAIL` em cada requisição. A configuração vazia mantém o painel desativado. O esquema inicial inclui lançamentos em centavos, registro de alterações de vigência e fila de avisos. O painel não exibe coordenadas, mensagens, dados de retirada ou campos privados das revisões. O administrador entra diretamente em `/admin`, sem emissão de tags próprias. O e-mail administrativo fica fora da lista e da contagem de clientes.

A migração `000002_impersonation` cria a tabela `admin_impersonations`. O acesso como cliente registra o administrador, a conta escolhida, o início, o limite de tempo e o encerramento explícito. O vínculo vale apenas para a sessão que iniciou o acesso, por até 30 minutos. A autenticação continua sendo a do administrador. Em cada requisição, o servidor verifica o e-mail administrativo antes de aplicar a identidade do cliente. Durante esse período o administrador vê os dados privados e pode executar as ações disponíveis ao cliente, inclusive alterações persistentes. O painel fica bloqueado até o retorno ou vencimento. A sessão original do cliente permanece independente.

A tabela `customers` registra o pedido de teste gratuito na conta. O titular sem Proteção ativo pode solicitar um teste em `/minhas` ou `/minhas/assinatura`. Em `/admin/testes`, a aprovação libera 168 horas a partir da confirmação, registra o operador em `plan_changes` e agenda o aviso por e-mail na mesma transação. A conta conserva a data final do teste para impedir uma segunda liberação. A faixa vermelha aparece enquanto essa data coincide com a vigência ativa. O teste não gera lançamento financeiro.

O pacote `internal/admin` grava a alteração de plano, a identificação do operador e os avisos opcionais na mesma transação. Lançamentos de pagamentos e alterações de plano são independentes. Uma referência só pode existir uma vez entre pagamentos ativos. O comando `src/cmd/plano` atua diretamente na vigência, sem produzir registros do painel nem avisos.
