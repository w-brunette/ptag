# Arquitetura do PTAG

O PTAG é um monólito modular em Go com PostgreSQL. Um único processo web atende as áreas pública, do cliente e administrativa.

## Módulos

| Código | Responsabilidade |
| --- | --- |
| [Inicialização](../src/cmd/ptag/main.go) | Carregar a configuração, abrir o banco, injetar dependências e iniciar o Echo. |
| [Web](../src/internal/web) | Interpretar requisições HTTP e renderizar páginas ou fragmentos HTML. |
| [Tags](../src/tags) | Gerenciar perfis de pet, produto e objeto pessoal, revisões, leituras, mensagens e empréstimos. |
| [Acesso](../src/internal/access) | Validar identidade, gerenciar login, sessões e acesso como cliente e enviar avisos. |
| [Administração](../src/internal/admin) | Gerenciar planos, testes, pedidos e pagamentos. |
| [Pix](../src/internal/pix) e [documentos](../src/internal/documents) | Gerar cobranças Pix, imagens de QR Code e etiquetas em PDF. |

## Onde colocar cada mudança

Os handlers usam as APIs de [tags](../src/tags/api/api.go), [acesso](../src/internal/access/api/api.go) e [administração](../src/internal/admin/api/api.go). Cada módulo mantém a implementação em seu próprio diretório `internal`.

| Camada | Responsabilidade |
| --- | --- |
| `domain` | Decidir regras de negócio usando apenas a biblioteca padrão. |
| `application` | Coordenar casos de uso por meio de interfaces, sem depender de Echo ou GORM. |
| `repository` | Definir os contratos de persistência de cada operação. |
| `infrastructure/postgres` | Executar consultas, relatórios, gravações, bloqueios e transações com GORM e SQL. |

Para criar uma tela, adicione o [template](../src/internal/web/templates) na área correspondente, registre o layout e o modelo em `screens` no [renderizador](../src/internal/web/renderer.go) e chame `c.Render` no handler. Use `components` para trechos compartilhados, Sass com Bootstrap para estilos, HTMX para trocar fragmentos e JavaScript com Fetch para tratar dados no navegador.

## Fluxos e garantias

### Login e emissão

O link vale 15 minutos e a sessão dura 24 horas. O banco guarda apenas os hashes. Na confirmação por POST, `WithLogin` consome o link, cria a conta se necessário, emite a tag do modelo escolhido e abre a sessão em uma transação. A recuperação de acesso não emite tags. O QR Code contém apenas a URL pública com o UUID da tag.

### Publicação e leitura

- **Publicação.** Sob bloqueio da tag, o serviço confere o titular e a revisão de origem, grava a nova revisão com imagem e campos JSONB e atualiza o perfil na mesma transação. Chaves estrangeiras compostas vinculam cada revisão à tag correta.
- **Consulta pública.** Em `GET /t/:id`, a [aplicação](../src/tags/internal/application/read.go) verifica pausa, publicação e validade. A resposta exibe apenas campos públicos, sem cache. Tags indisponíveis e inexistentes recebem a mesma página neutra.
- **Registro.** Com Proteção ativo, inclusive em teste, o servidor reconfirma a vigência e grava a revisão exibida. Para tags indisponíveis, grava apenas a tentativa com motivo privado, sem revisão. Tags inexistentes não geram registro. Uma falha de gravação interrompe a requisição.
- **Histórico.** A emissão e as gravações de histórico usam bloqueio da conta para verificar as cotas. Após 1.000 registros por conta no mês UTC, somente formulários de contato geram recibos (contact_only), fora do histórico. Recibos sem mensagem expiram em 30 minutos e são removidos na próxima emissão de recibo excedente da tag. Cada requisição dentro da cota conta como leitura, inclusive recargas e acessos automáticos. O histórico e o painel consideram as 50 leituras mais recentes por tag e mês UTC. A tela mostra até 100 registros. O vencimento suspende novas gravações e preserva o histórico. A consulta de revisões antigas expõe apenas campos públicos.

### Retiradas e devoluções

Cada linha de `tag_loans` representa uma retirada e sua eventual devolução. Uma retirada sem devolução está pendente. Um [índice único parcial](../migrations/000001_initial.up.sql) limita cada tag a uma retirada aberta.

Em [ApplyMovement](../src/tags/internal/infrastructure/postgres/loans.go), a transação verifica titular e Proteção ativo, bloqueia a tag e compara a última movimentação com a versão do formulário. O [domínio](../src/tags/internal/domain/loans.go) valida a transição e o prazo pela data de São Paulo antes da gravação. O cookie `ptag_loan` guarda apenas o UUID para retorno após o login. Cada requisição exige nova autorização.

### Mensagens e avisos

O formulário usa o identificador da leitura por até 30 minutos. No envio, o servidor verifica tag, validade, preferências e saldo. O bloqueio da tag protege a contagem mensal. Cada mensagem corresponde a uma leitura. O visitante decide se compartilha a localização. O histórico mostra as 100 mensagens mais recentes.

A leitura ou mensagem e o aviso entram na mesma transação. O consumidor reserva avisos com `SKIP LOCKED`, libera a conexão, chama o provedor e confirma a entrega separadamente. São até cinco tentativas em 24 horas. Uma falha após o envio e antes da confirmação pode duplicar o aviso.

### Administração, planos e pagamentos

- **Painel.** A cada requisição a `/admin`, o servidor compara o e-mail da conta no banco com `ADMIN_EMAIL`. Sem configuração, o painel fica desativado. O painel oculta mensagens, coordenadas, retiradas e campos privados.
- **Acesso como cliente.** A sessão administrativa pode assumir uma conta por até 30 minutos. O servidor registra operador, cliente, início, limite e encerramento explícito. O administrador pode ver dados privados e fazer alterações persistentes. O painel fica bloqueado até o retorno ou vencimento. A sessão do cliente permanece independente.
- **Plano.** O domínio rejeita alterações repetidas ou desatualizadas. A transação registra vigência, operador e avisos opcionais. O próprio cliente ativa o teste gratuito de 168 horas uma única vez por conta, sem lançamento financeiro.
- **Pagamento.** O domínio valida valor em centavos, referência, meio e data de recebimento no horário de Brasília. A referência é única entre pagamentos ativos. Lançamentos manuais e alterações de plano são independentes. Na confirmação Pix, `WithBilling` bloqueia pedido e conta e grava pagamento, renovação, avisos e vínculo ao pedido em uma transação.

## Banco e validação

Use golang-migrate com uma nova [migração sequencial](../migrations) por alteração de esquema. O processo web não altera tabelas ao iniciar.

O [teste de arquitetura](../src/internal/web/boundary_test.go) verifica os limites entre camadas. O [teste de reversão](../src/internal/web/repository_test.go) verifica a recuperação de falhas no login e no Pix. Siga a [orientação de validação](validacao.md) para escolher os testes, incluindo PostgreSQL isolado para autorização, concorrência e transações.

## Pendências

As etiquetas NFC e a automação do cancelamento e do expurgo previstos na [política de retenção](../src/internal/web/templates/public/retention.html) ainda estão pendentes.

## Fotos das tags

A migração 2 adiciona miniaturas e referências entre revisões da mesma tag. Aplique a migração antes de atualizar o binário. Para voltar ao binário anterior, reverta também a migração 2 com as gravações paradas e espaço para materializar as cópias. A versão antiga não resolve referências.

Novos uploads são processados um por vez por processo. O PTAG corrige a orientação, limita a imagem a 1.280 pixels no lado maior e 150 KiB e gera uma miniatura quadrada de 128 pixels para os cartões. PNGs transparentes que ultrapassam o orçamento passam a JPEG com fundo branco. Cada revisão que mantém uma foto aponta para a revisão original da mesma tag. As imagens anteriores à migração continuam legíveis e não são convertidas em lote.

Para medir a renderização de perfis e o processamento de imagens localmente, execute `go test -run TestPhotoSizes -bench 'Benchmark(PhotoUpload|ProfileHTTP)$' -cpu 1 -benchmem ./src/tags ./src/internal/web`. Esses testes usam dados sintéticos em memória. Não incluem PostgreSQL, rede ou o custo das notificações.
