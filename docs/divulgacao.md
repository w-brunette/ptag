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

Use um aplicativo aprovado do tipo **installed app** com retorno exato em `http://127.0.0.1:18765/callback`. O ID público do aplicativo é fornecido pelo Reddit. Não informe a senha do Google.

No VS Code, use **Reddit — Testar login** com o Client ID de [aplicativos do Reddit](https://www.reddit.com/prefs/apps). O teste solicita apenas a identificação da conta e não publica.

Depois, escolha **Reddit — Prévia** para revisar os textos. **Reddit — Publicar** pede o ID do aplicativo e abre o Reddit no navegador. Entre com o Google se necessário e confira a conta selecionada. **Autorizar inicia o envio de todos os textos**. O comando solicita as permissões `identity` e `submit`, aguarda até três minutos e mantém o token temporário apenas em memória.

No terminal, defina `REDDIT_CLIENT_ID` para usar o navegador. Sem essa variável, o comando ainda aceita `REDDIT_USER` e `REDDIT_ACCESS_TOKEN` juntos.

No terminal, execute na raiz do projeto.

- Prévia local com `go run ./src/cmd/reddit`.
- Envio de todos os arquivos com `go run ./src/cmd/reddit -publicar`.
- Para selecionar apenas uma comunidade, use `go run ./src/cmd/reddit -comunidade brdev`. Acrescente `-publicar` para enviar e `-categoria ID` se necessário.

Textos repetidos aparecem na prévia com aviso e bloqueiam o envio do lote. Se a API falhar durante o envio, confira as publicações já realizadas antes de retomar apenas as pendentes com o filtro `-comunidade`.
