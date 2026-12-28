# PTAG — Identificação e rastreabilidade por NFC e QR Code

A PTAG permite identificar pets, produtos, equipamentos e outros itens. Cada tag tem um link público permanente e um perfil editável. Quem lê a tag consulta os dados públicos pelo navegador do celular, sem instalar aplicativo, criar conta ou pagar.

## Dois casos de uso para o lançamento

A página inicial apresenta dois caminhos. Ambos usam o mesmo cadastro, a mesma página de consulta e a mesma área privada.

| Caso de uso | Objetivo | Campos sugeridos | Exemplo de uso |
| --- | --- | --- | --- |
| Identificação de pets | Facilitar o contato com o responsável | Nome, raça, cidade e telefone | Quem encontra a Megui toca em **Ligar** para falar com o responsável. |
| Rastreabilidade de produtos | Identificar uma unidade e acompanhar ocorrências relatadas por quem lê a tag | Produto, modelo, número de série e link do manual | Ao receber uma furadeira, a pessoa consulta o número de série e registra “Recebida no depósito 2, sem avarias”. |

**Proposta para manter o cadastro flexível.** Cada caminho sugere um modelo de perfil. O cliente pode renomear, remover ou acrescentar campos e começar com um perfil em branco para qualquer outro uso. O modelo orienta o preenchimento. A contratação da rastreabilidade é opcional e separada da escolha do modelo.

O lançamento oferece apenas QR Code digital. A escolha do perfil leva diretamente ao formulário de emissão. Os requisitos de etiquetas NFC, preços e envio físico abaixo ficam reservados para uma etapa futura.

## Piloto digital

O limite por conta é de 10 tags no gratuito e 100 no Proteção, incluindo as pausadas. O Proteção registra até 5.000 leituras por mês UTC na conta. Depois disso, as consultas públicas, os alertas e as mensagens continuam disponíveis. Ao vencer o plano, as tags existentes são preservadas. Os dois planos incluem consulta, edição e download em PNG e PDF. Apenas o plano Proteção ativo permite consultar o histórico de leituras e as revisões anteriores. O plano Proteção é ativado manualmente por conta até uma data em UTC. Cada tag possui preferências de avisos de leitura e mensagens. O modo perdido exibe um aviso, recebe mensagens e ativa alertas. O visitante pode compartilhar sua localização ao enviar uma mensagem. Os preços, cotas de edição e pagamentos descritos para etapas comerciais futuras não se aplicam ao piloto.

## Controle de retirada

O titular pode ativar o controle por tag de produto ou objeto pessoal com o plano Proteção ativo. Somente ele informa o nome do responsável pela retirada, o destino opcional e a data prevista opcional. Apenas uma retirada pode estar aberta por item. O nome informado não concede acesso. O perfil público oferece um atalho para a tela privada, sem divulgar a situação da retirada. Com o plano ativo, a devolução permanece disponível mesmo se a tag for pausada. Ao vencer, as movimentações ficam suspensas e os registros são preservados até a renovação. Para desativar o controle, o titular precisa concluir a devolução. A desativação mantém o histórico.

## Proposta futura de preços e serviços por tag

| Formato | Preço inicial | Entrega | Consultas públicas |
| --- | --- | --- | --- |
| Etiqueta NFC | R$ 39,99 | Envio físico com frete | 12 meses incluídos na compra. Mensalidade a partir do 13º mês. |
| QR Code digital | R$ 0,00 | Download sem frete | Mesmo serviço mensal da NFC. Início da cobrança a confirmar. |

### Serviços comuns aos dois formatos

- **Cadastro e edições.** Primeiro cadastro e duas edições sem custo adicional. A partir da terceira edição, R$ 1,99 por edição.
- **Consultas.** A mensalidade dá direito a consultas ilimitadas e histórico de datas e horários. O valor ainda está em discussão.
- **Rastreabilidade opcional.** R$ 9,99 por mês para até 12 mensagens mensais, a partir da contratação.

## Fluxo da primeira versão

### Jornada do visitante

1. **Escolher o uso.** Pet, produto ou perfil personalizado, com um exemplo do que será exibido.
2. **Solicitar o QR Code.** Revisar o perfil escolhido e informar o e-mail para receber um link. A confirmação cria o QR Code. O cliente também pode emitir a tag diretamente em **Minhas tags** após entrar na conta.

### 1. Obter a tag

Cada tag recebe um link público exclusivo.

**Etiqueta NFC (etapa futura)**

1. O cliente informa o endereço de entrega e confere o valor da etiqueta e do frete antes de pagar via Pix.
2. Após a confirmação do pagamento, o administrador grava o link público na etiqueta, confere a leitura e marca o pedido como **Liberado**.
3. A PTAG envia o link privado ao e-mail cadastrado. O administrador despacha a etiqueta e marca o pedido como **Enviado**. O administrador contrata o frete manualmente.

**QR Code digital**

A emissão é gratuita. A PTAG gera o QR Code automaticamente, marca a tag como liberada e envia o link privado ao e-mail cadastrado. O cliente baixa a imagem na área privada e pode imprimi-la. Esse fluxo dispensa endereço de entrega, frete e pagamento pela emissão. A cobrança se aplica apenas aos serviços.

### 2. Acessar e publicar o perfil

O cadastro, a edição, a prévia e a consulta pública devem funcionar em celulares a partir de 320 pixels de largura, sem rolagem horizontal. Em telas estreitas, organizar os campos em uma coluna, usar controles com pelo menos 44 pixels de altura para toque e abrir o teclado adequado para telefone ou URL.

Cada e-mail confirmado identifica uma conta. Em **Minhas tags**, o cliente pode selecionar **Criar outro QR Code**, escolher um modelo e iniciar o cadastro sem confirmar novamente o e-mail enquanto a sessão estiver ativa. Cada tag tem seu próprio link público, endereço de gerenciamento autenticado, revisões, leituras e serviços. Pausar ou editar uma tag não altera as outras.

O link recebido por e-mail abre a área privada sem senha. A recuperação abre a lista de todas as tags do cliente. Somente o titular autenticado pode acessar os endereços de gerenciamento. O cliente seleciona **Entrar ou criar conta** e informa o e-mail. A resposta é a mesma para contas novas ou existentes. A conta só é criada ao confirmar o e-mail pelo link de uso único. Em **Minhas tags**, o cliente pode criar a primeira tag ou consultar e editar as existentes. O login não gera novas tags. A sessão dura 24 horas ou até o cliente selecionar **Sair**.

O cliente escolhe o modelo de pet, o de produto ou o perfil em branco, preenche os dados, confere uma prévia da página pública e salva. A área privada mostra o preço antes de confirmar uma edição paga, o saldo de edições, a validade do acesso e o histórico de cada tag. Alterar o perfil mantém o mesmo link público.

#### Revisões do perfil

A primeira publicação cria a **revisão 1** da tag. Cada edição salva com sucesso cria uma nova revisão numerada em sequência, com data e hora, sem sobrescrever as anteriores. A regra vale também para edições gratuitas e mudanças de visibilidade. Cancelamentos, erros e salvamentos sem mudanças não geram revisão.

Cada revisão preserva a imagem, a descrição e os campos com seus nomes, tipos, valores e visibilidade naquele momento. Substituir a imagem mantém a anterior disponível no histórico privado. Com o perfil publicado, a tag habilitada e as consultas vigentes, o link público apresenta a revisão atual e não permite abrir versões anteriores.

### 3. Consultar pelo celular

A leitura da tag abre a página no navegador do Android ou iOS. A página segue esta ordem.

| Posição | Conteúdo |
| --- | --- |
| Cabeçalho | Foto PNG ou JPEG da câmera ou do dispositivo e descrição pública logo abaixo. Ambos têm posição fixa. |
| Dados do perfil | Campos dinâmicos públicos. O cliente define nome, valor e visibilidade e pode repetir tipos, como dois telefones. |
| Final da página | Formulário opcional de mensagem quando a rastreabilidade está ativa e há saldo. |

**Tipos de campo propostos para o lançamento**

| Tipo | Cadastro | Consulta |
| --- | --- | --- |
| Texto | Até 200 caracteres | Texto simples |
| Telefone | Número com código do país | Número formatado com botão **Ligar** |
| URL | Endereço iniciado por `https://` ou `http://` | Link para abrir o endereço |

Novos campos dinâmicos começam privados. A resposta pública deve omitir seus nomes e valores até que o cliente os torne públicos. Se o perfil ainda não tiver sido publicado, a página informa que não há dados disponíveis. O link da tag nunca permite editar o perfil ou consultar o histórico.

### 4. Consultar o histórico e registrar ocorrências

**Histórico do plano Proteção.** No plano gratuito e fora do período de teste, as consultas não geram histórico. Durante a assinatura ou o teste ativo, cada leitura registra a tag, a data, a hora e a revisão exibida naquela consulta. Na área privada, o responsável vê as leituras da mais recente para a mais antiga e pode abrir cada uma para conferir o conteúdo público exibido na época. Campos privados naquela revisão ficam fora dessa visualização, mesmo que se tornem públicos depois.

**Rastreabilidade opcional.** Com o plano ativo, quem consulta a tag pode enviar uma mensagem de texto por consulta. A PTAG vincula a mensagem à leitura e à mesma revisão exibida ao visitante. Apenas o responsável pela tag pode consultar a mensagem no histórico. Para um produto, a mensagem pode descrever um recebimento, uma inspeção ou uma avaria. Para um pet, pode informar onde ele foi visto.

**Exemplo.** Um visitante abre a revisão 2 de um produto. Enquanto a página está aberta, o responsável publica a revisão 3. Se o visitante enviar uma mensagem pela página já aberta, ela permanece ligada à leitura da revisão 2. Uma nova leitura abre a revisão 3.

O histórico registra relatos dos visitantes. A leitura por si só não confirma a identidade de quem abriu o link, a localização do item ou a realização de uma inspeção.

**Cota mensal.** A cota pertence à tag e reinicia no primeiro dia de cada mês às 00h UTC. Alterar a revisão não reinicia a cota. Apenas mensagens gravadas com sucesso consomem a cota. A área privada mostra o consumo e a próxima renovação. Após a 12ª mensagem, o formulário fica indisponível até o próximo ciclo, sem cobrança por excedente. Os dados públicos continuam acessíveis enquanto o serviço de consultas estiver ativo.

## Pagamentos via Pix (etapa futura)

Para a compra da etiqueta NFC e os serviços pagos dos dois formatos, a PTAG gera uma cobrança no [Checkout Integrado da InfinitePay](https://www.infinitepay.io/checkout) com identificador único e valor esperado. Ao receber uma notificação, o servidor [confirma a transação pela API](https://www.infinitepay.io/checkout-documentacao) em `/payment_check`. Confere aprovação, conta recebedora, pedido, meio de pagamento e valor antes de liberar a compra ou o serviço uma única vez. O retorno do navegador não comprova o pagamento.

## Requisitos funcionais do primeiro lançamento

### Acesso e proteção do perfil

- **Responsável e administrador.** Restringir a fila de pedidos, a gravação e o despacho a administradores autenticados. O link do cliente não concede acesso administrativo.
- **Acesso privado.** Usar links de uso único válidos por 15 minutos. Permitir sair da sessão e limitar pedidos repetidos de recuperação. Tratar perda de acesso ao e-mail por atendimento manual com verificação de titularidade. Ao trocar o e-mail, confirmar o novo endereço e invalidar os links e sessões anteriores.
- **Publicação.** Exigir descrição e deixar a foto opcional, com até 5 MB. Avisar na prévia que o cabeçalho será público. Impedir acesso público direto a imagens substituídas.

### Edições e rastreabilidade

- **Edições simultâneas.** Se a revisão mudou enquanto o cliente editava, pedir que confira a versão atual antes de salvar. Uma edição com vários campos gera uma única revisão e consome no máximo uma edição. Repetir a mesma solicitação não cria revisão nem cobrança duplicada.
- **Mensagens.** Validar a leitura, a disponibilidade da tag, o plano e o saldo no envio, inclusive em páginas abertas anteriormente. Aceitar uma mensagem por leitura, limitar envios repetitivos e contar apenas uma vez cada envio confirmado. Guardar a hora da leitura e a do envio separadamente.

### Disponibilidade e renovação

- **Pausa voluntária.** O responsável pode desativar e reativar a tag na área privada. A pausa oculta o perfil e bloqueia mensagens. Não altera o link, o histórico, a revisão, o saldo de edições ou o vencimento. Informar antes da confirmação que a pausa não cancela o plano.
- **Consulta indisponível.** Antes da publicação, durante a pausa ou sem acesso vigente, mostrar uma página neutra e impedir acesso público à imagem e ao formulário. Somente com Proteção ativo, registrar a tentativa sem revisão, com o motivo visível apenas ao responsável. A prévia privada não gera leitura.
- **Vencimento.** Sem renovação da rastreabilidade, desativar o formulário. Manter o perfil publicado acessível se a tag estiver habilitada e as consultas continuarem vigentes. A área privada continua disponível para renovação. O histórico anterior volta a ficar acessível após a renovação. Renovar mantém o link e a revisão. A renovação não desfaz uma pausa voluntária. Reativar uma tag com acesso vencido não dispensa a renovação.

### Pagamentos e atendimento

- **Pagamento pendente.** Permitir que o administrador consulte novamente o pagamento no provedor se a notificação falhar. Não liberar serviços por comprovante enviado pelo cliente.
- **Entrega.** Definir região atendida e preço do frete antes de abrir vendas. Exibir o contato de suporte na área privada e na recuperação de acesso. Tratar extravio, cancelamento e reembolso manualmente, registrando a data e o resultado no pedido. Um pedido cancelado não pode seguir para despacho.

## Decisões para fechar o escopo

As propostas desta seção ainda dependem de aprovação. As três primeiras decisões afetam o cadastro, a cobrança e a conservação do histórico.

### 1. Quando começa o acesso público?

- **NFC.** Contar os 12 meses incluídos a partir da primeira publicação. A leitura de teste do administrador não inicia o prazo.
- **QR Code.** Permitir emissão, download, preenchimento e prévia gratuitamente. Na primeira publicação, apresentar o preço do serviço e solicitar o Pix. Até a confirmação, manter o cadastro como rascunho privado. O rascunho não consome edições. Ao confirmar o Pix, publicar a revisão 1 e iniciar o período pago.

### 2. Como evitar cobranças sobrepostas?

| Situação por tag | Proposta de cobrança mensal |
| --- | --- |
| NFC nos 12 meses incluídos | R$ 0,00 para consultas. Se contratar rastreabilidade, pagar R$ 9,99. |
| QR Code ou NFC após os 12 meses | R$ 2,99 pelas consultas ou R$ 9,99 pelas consultas com rastreabilidade. |
| Edições adicionais | Somar R$ 1,99 por edição paga e cobrar via Pix no fechamento do mês, inclusive no primeiro ano. |

- **Renovação.** Enviar link Pix por e-mail antes do vencimento. Um pagamento antecipado estende o prazo a partir do vencimento. Após interrupção, o novo mês começa na confirmação do Pix. Reiniciar a cota de mensagens apenas no início do ciclo pago, sem acumular saldo.
- **Troca de plano.** Aplicar a troca na próxima renovação de um plano pago, sem cálculo proporcional. Durante o período incluído da NFC, permitir contratar rastreabilidade imediatamente, preservando a data final das consultas incluídas.
- **Edições.** Se a única mudança for ocultar dados, criar revisão sem consumir saldo ou cobrar. Uma fatura de edições em atraso bloqueia apenas novas edições pagas.

### 3. Por quanto tempo preservar o histórico?

A [política de retenção](../src/internal/web/templates/public/retention.html) fica disponível sem login em `/politica-de-retencao`. Para assinaturas pagas sem renovação, o cancelamento da conta está previsto para 7 dias corridos após o vencimento. A exclusão permanente está prevista para 7 dias após o cancelamento, ressalvados os registros cuja conservação seja obrigatória. A regra não se aplica ao uso exclusivamente gratuito nem ao teste encerrado sem contratação. O cancelamento e a exclusão ainda não são automatizados.

## Para uma próxima versão

- Campos de data no formato `dd/mm/aaaa` e documentos PDF com acesso conforme a visibilidade do campo.
- Integração com transportadoras e renovação automática.
- Planos de maior volume, se houver demanda. Valores mensais sugeridos por tag de R$ 14,99 para 30 mensagens, R$ 19,99 para 60, R$ 29,99 para 120 e R$ 49,99 para 300.

## Critérios de aceite do lançamento

- [ ] Em um celular, é possível preencher o cadastro, incluir e remover campos, abrir a prévia e voltar sem perder os dados. A prévia e a consulta acomodam links longos e telefones sem cortar conteúdo.

- [ ] O cliente gera e baixa o QR Code sem informar endereço, pagar frete ou receber cobrança pela emissão.
- [ ] Um Pix pendente não libera a preparação da etiqueta NFC. Duas notificações do mesmo pagamento geram apenas uma liberação.
- [ ] O cliente recupera o acesso por e-mail e não consegue abrir o perfil privado de outro cliente.
- [ ] A leitura por NFC e por QR Code abre a página pública no celular. Quando há um telefone público, o botão **Ligar** abre o discador com o número correto.
- [ ] O cliente consegue publicar um perfil de produto sem campos de pet e um perfil em branco personalizado para outro uso.
- [ ] Escolher o modelo de produto não gera cobrança. Com o plano ativo, uma ocorrência aparece apenas no histórico privado da tag consultada, com data e hora.
- [ ] Um endereço marcado como privado não aparece na página nem nos dados enviados ao navegador.
- [ ] O cadastro inicial preserva as duas edições. A terceira edição exibe o custo de R$ 1,99 antes da confirmação.
- [ ] Ao trocar a foto e ocultar um telefone em um único salvamento, a PTAG cria uma só revisão. Uma leitura anterior preserva a foto e o telefone exibidos na época. Uma nova leitura mostra a foto atual e omite o telefone.
- [ ] Uma mensagem enviada após uma edição, a partir de uma página aberta antes dela, permanece vinculada à revisão originalmente exibida.
- [ ] A 12ª mensagem aparece no histórico. A 13ª é recusada sem bloquear consultas ou ligações.
- [ ] A renovação confirmada mantém o link público e respeita a pausa voluntária.
- [ ] Sem confirmar o e-mail, o visitante não inicia o Pix da NFC nem emite um QR Code. Links vencidos ou usados não abrem uma nova sessão.
- [ ] Um cliente não consegue liberar pedidos ou acessar a fila administrativa. Após a troca de e-mail, sessões e links antigos deixam de funcionar.
- [ ] A publicação aceita um perfil sem foto, rejeita imagem acima de 5 MB e impede acesso público à foto substituída pelo endereço antigo.
- [ ] Se duas pessoas editarem a mesma revisão, o segundo envio não sobrescreve o primeiro sem confirmação. Repetir uma operação concluída não duplica a cobrança nem a revisão.
- [ ] Durante a pausa, uma página já aberta não consegue enviar mensagem. Reativar a tag com consultas vigentes restaura o mesmo perfil sem consumir edição.
- [ ] Se a notificação do Pix falhar, a consulta manual confirma o pagamento uma única vez. Um pedido cancelado não pode ser despachado.
- [ ] Com uma vaga restante, dois envios simultâneos de leituras distintas geram apenas uma mensagem. Reenviar a mensagem aceita não consome outra vaga.

### Testes adicionais se as propostas forem aprovadas

- [ ] O QR Code sem pagamento permite prévia privada. A leitura pública não exibe o rascunho. A confirmação do Pix publica a primeira revisão uma única vez.
- [ ] A leitura de teste da NFC não inicia os 12 meses. O fim da rastreabilidade durante esse período mantém as consultas incluídas.
- [ ] Ao renovar com rastreabilidade, o cliente não recebe uma segunda cobrança de consultas. Pagar antecipadamente não antecipa a renovação da cota.
- [ ] Ocultar um campo sem outras mudanças preserva o saldo de edições.
- [ ] Uma leitura de mais de 12 meses continua ligada à imagem e aos campos públicos da época, mesmo após vencimento e renovação.
