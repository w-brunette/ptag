# Textos para divulgar o PTAG

## Amigos e família

Oi, pessoal! 👋 Criei o PTAG pra ajudar quem encontra algo perdido a falar com o dono.

Você cria um QR Code grátis, imprime e coloca na mala, na mochila ou na coleira do pet. Se você incluir seu telefone, quem encontrar pode apontar a câmera do celular e te ligar. Nem precisa instalar aplicativo!

Quer experimentar a versão completa? Em **Meu plano**, peça o teste grátis. Assim que eu aprovar, você tem **7 dias pra usar tudo**, sem cobrança automática.

Se puderem testar, me contar o que acharam e mandar o link pros amigos, vão me ajudar muito 😊

https://ptag.wevb.com.br/

## Reddit, LinkedIn e outros grupos

**Se alguém encontrasse sua mochila hoje, como faria pra te avisar?**

Foi pensando nisso que criei o PTAG. Você escolhe quais informações deixar visíveis, gera um QR Code e imprime a etiqueta. Quem lê o código abre o perfil no navegador, sem instalar nada nem criar conta.

Dá pra identificar uma mala, colocar um contato na coleira do cachorro ou deixar o modelo e o número de série numa ferramenta. Se mudar de telefone, é só atualizar o perfil. A etiqueta continua valendo.

Criar e editar as tags é grátis. O plano Proteção também permite receber mensagens privadas e controlar empréstimos, como registrar quem levou a furadeira e quando devolveu.

Quer experimentar a **versão completa grátis por 7 dias**? Solicite o teste em **Meu plano**. O prazo começa após a aprovação, sem cobrança automática.

https://ptag.wevb.com.br/

O que vocês identificariam primeiro? Se conhecem alguém que vive perdendo as chaves ou emprestando ferramentas, compartilhem o link com esses amigos!

## Publicação pelo Reddit

O comando local usa o texto em português de [post.txt](../src/cmd/reddit/post.txt). A primeira linha é o título. Para conferir a prévia sem enviar nada, execute `go run ./src/cmd/reddit`.

Antes de usar a API externa, obtenha [aprovação do Reddit para o uso comercial](https://support.reddithelp.com/hc/en-us/requests/new?tf_42139884615700=api_request_type_enterprise_clone&ticket_form_id=14868593862164) e confira as regras da comunidade sobre divulgação e automação. A [política do Reddit](https://support.reddithelp.com/hc/en-us/articles/42728983564564-Responsible-Builder-Policy) proíbe publicar textos iguais ou substancialmente semelhantes em várias comunidades.

Para um aplicativo externo aprovado, configure no ambiente do processo `REDDIT_USER` (sem u/) e `REDDIT_ACCESS_TOKEN` (token OAuth temporário com escopo `submit`). O comando não faz login nem lê arquivos .env. Evite salvar o token no projeto ou no histórico do terminal.

Substitua NOME pelo nome da comunidade sem r/. Este comando publica imediatamente uma vez.

```sh
go run ./src/cmd/reddit -comunidade NOME -publicar
```

Quando a comunidade exigir categoria, acrescente `-categoria ID` com o identificador correspondente. Se faltar confirmação, confira o perfil antes de reenviar.

### Várias comunidades

No VS Code, escolha **Reddit — Prévia** e pressione F5. Informe, por exemplo, `SaaSBrasil, MicroSaaSBR`. Há três rascunhos de exemplo em [posts](../src/cmd/reddit/posts). Confira as regras de cada grupo antes de usar **Reddit — Publicar** com a mesma lista.

Para conferir pelo terminal, use `go run ./src/cmd/reddit -comunidade SaaSBrasil,MicroSaaSBR`. Acrescentar `-publicar` envia os textos em sequência.

Cada comunidade do lote precisa de um arquivo próprio em `src/cmd/reddit/posts/nome.txt`, com nome em minúsculas, título, linha em branco e corpo. No envio individual, esse arquivo tem preferência sobre o texto padrão. O comando ignora nomes repetidos e valida a lista inteira antes de enviar. Se houver erro durante o envio, ele para. Confira as publicações já realizadas antes de retomar apenas as pendentes. Para categorias específicas, envie individualmente.
