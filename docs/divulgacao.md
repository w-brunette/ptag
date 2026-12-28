# Textos para divulgar o PTAG

## WhatsApp para amigos e família

```text
Oi, pessoal! 👋 Acabei de lançar o *PTAG* e queria pedir uma ajuda pra vocês.

🎒 Se alguém encontrasse sua mochila hoje, como faria pra te avisar?

Com o PTAG, você cria uma etiqueta com QR Code, imprime e prende na mochila. Quem encontrar abre o perfil pelo celular, sem instalar nada. Você escolhe quais dados mostrar e pode atualizar o contato sem trocar a etiqueta.

🐶 Também dá pra usar na coleira do seu pet ou na mala de viagem.

✅ Você pode criar até 10 etiquetas grátis.

No *Proteção*, dá pra ativar o modo perdido e receber mensagens privadas de quem encontrar o item. Também dá pra registrar pra quem você emprestou uma ferramenta e quando ela voltou.

🎁 Em *Meu plano*, você pode testar o Proteção por 7 dias grátis, sem cobrança automática.

👉 https://ptag.wevb.com.br/

Minha meta é chegar aos primeiros 1.000 clientes. Se puderem criar uma etiqueta e me contar como foi, já vão me ajudar muito! ❤️
```

## LinkedIn e outros grupos

**Você trocou de telefone. E agora, quem encontrar sua mala vai ligar pra qual número?**

Foi pensando em situações assim que criei o PTAG. Você imprime uma etiqueta com QR Code e escolhe quais informações aparecem quando alguém lê o código. Se o telefone mudar, basta atualizar o perfil. A etiqueta continua valendo.

No plano gratuito, você pode cadastrar até 10 tags e baixar as etiquetas em PDF. Quem lê o código abre o perfil no navegador, sem precisar de conta ou aplicativo.

Prefere manter seu telefone em privado? Com o plano Proteção, quem encontrar a mala pode enviar uma mensagem pela etiqueta e, se quiser, compartilhar a localização naquele momento.

Você pode ativar o teste gratuito de 7 dias em **Meu plano**, sem cobrança automática.

https://ptag.wevb.com.br/

Qual objeto você identificaria primeiro?

## Publicação pelo Reddit

Cada arquivo `.txt` em [posts](../src/cmd/reddit/posts) define uma comunidade. Por exemplo, `brdev.txt` corresponde a r/brdev. Escreva o título na primeira linha, deixe uma linha em branco e inclua o corpo da publicação.

Antes de usar a API externa, obtenha [aprovação do Reddit para o uso comercial](https://support.reddithelp.com/hc/en-us/requests/new?tf_42139884615700=api_request_type_enterprise_clone&ticket_form_id=14868593862164) e confira as regras da comunidade sobre divulgação e automação. A [política do Reddit](https://support.reddithelp.com/hc/en-us/articles/42728983564564-Responsible-Builder-Policy) proíbe publicar textos iguais ou substancialmente semelhantes em várias comunidades.

Para um aplicativo externo aprovado, configure no ambiente do processo `REDDIT_USER` (sem u/) e `REDDIT_ACCESS_TOKEN` (token OAuth temporário com escopo `submit`). O comando não faz login nem lê arquivos .env. Evite salvar o token no projeto ou no histórico do terminal.

No VS Code, escolha **Reddit — Prévia** para revisar todos os textos. **Reddit — Publicar** pede o usuário e, em seguida, o token OAuth em um campo oculto, sem depender de `.env`. Ao confirmar o token, o comando envia todos os textos em ordem alfabética.

No terminal, execute na raiz do projeto.

- Prévia local com `go run ./src/cmd/reddit`.
- Envio de todos os arquivos com `go run ./src/cmd/reddit -publicar`.
- Para selecionar apenas uma comunidade, use `go run ./src/cmd/reddit -comunidade brdev`. Acrescente `-publicar` para enviar e `-categoria ID` se necessário.

Textos repetidos aparecem na prévia com aviso e bloqueiam o envio do lote. Se a API falhar durante o envio, confira as publicações já realizadas antes de retomar apenas as pendentes com o filtro `-comunidade`.
