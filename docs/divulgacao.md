# Textos para divulgar o PTAG

## WhatsApp para amigos e família

```text
Oi, pessoal! 👋 Criei o *PTAG* e queria compartilhar com vocês!

*Um QR Code pra recuperar o que você perdeu e lembrar o que emprestou.*

🎒 Perdeu a mochila ou a carteira? Marque como perdido e quem encontrar poderá entrar em contato com você.

🐶 Coloque uma etiqueta na coleira do seu pet.

🔧 Emprestou uma ferramenta? Registre quem pegou e quando devolveu.

É só criar a etiqueta, imprimir e colar. Quem ler o QR Code não precisa instalar nenhum aplicativo!

✅ Crie suas etiquetas gratuitamente.
🎁 Experimente a versão completa grátis por 7 dias, sem cobrança automática. Basta solicitar em *Meu plano*.

👉 https://ptag.wevb.com.br/

Se puderem testar, dar sugestões e compartilhar com os amigos, vão me ajudar muito! 😊
```

## Reddit, LinkedIn e outros grupos

**Se alguém encontrasse sua mochila hoje, como faria pra te avisar?**

Foi pensando nisso que criei o PTAG. Você escolhe quais informações deixar visíveis, gera um QR Code e imprime a etiqueta. Quem lê o código abre o perfil no navegador, sem instalar nada nem criar conta.

Dá pra identificar uma mala, colocar um contato na coleira do cachorro ou deixar o modelo e o número de série numa ferramenta. Se mudar de telefone, é só atualizar o perfil. A etiqueta continua valendo.

Criar e editar as tags é grátis. O plano Proteção também permite receber mensagens privadas e controlar empréstimos, como registrar quem levou a furadeira e quando devolveu.

Quer experimentar a **versão completa grátis por 7 dias**? Ative o teste em **Meu plano**. O prazo começa na hora, sem cobrança automática.

https://ptag.wevb.com.br/

O que vocês identificariam primeiro? Se conhecem alguém que vive perdendo as chaves ou emprestando ferramentas, compartilhem o link com esses amigos!

## Publicação pelo Reddit

Cada arquivo `.txt` em [posts](../src/cmd/reddit/posts) define uma comunidade. Por exemplo, `brdev.txt` corresponde a r/brdev. Escreva o título na primeira linha, deixe uma linha em branco e inclua o corpo da publicação.

Antes de usar a API externa, obtenha [aprovação do Reddit para o uso comercial](https://support.reddithelp.com/hc/en-us/requests/new?tf_42139884615700=api_request_type_enterprise_clone&ticket_form_id=14868593862164) e confira as regras da comunidade sobre divulgação e automação. A [política do Reddit](https://support.reddithelp.com/hc/en-us/articles/42728983564564-Responsible-Builder-Policy) proíbe publicar textos iguais ou substancialmente semelhantes em várias comunidades.

Para um aplicativo externo aprovado, configure no ambiente do processo `REDDIT_USER` (sem u/) e `REDDIT_ACCESS_TOKEN` (token OAuth temporário com escopo `submit`). O comando não faz login nem lê arquivos .env. Evite salvar o token no projeto ou no histórico do terminal.

No VS Code, escolha **Reddit — Prévia** para revisar todos os textos. **Reddit — Publicar** envia todos em ordem alfabética, sem solicitar os nomes dos canais.

No terminal, execute na raiz do projeto.

- Prévia local com `go run ./src/cmd/reddit`.
- Envio de todos os arquivos com `go run ./src/cmd/reddit -publicar`.
- Para selecionar apenas uma comunidade, use `go run ./src/cmd/reddit -comunidade brdev`. Acrescente `-publicar` para enviar e `-categoria ID` se necessário.

Textos repetidos aparecem na prévia com aviso e bloqueiam o envio do lote. Se a API falhar durante o envio, confira as publicações já realizadas antes de retomar apenas as pendentes com o filtro `-comunidade`.
