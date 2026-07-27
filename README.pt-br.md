🇧🇷 Português | 🇺🇸 [English](README.md)

# listunsub

![Version](https://img.shields.io/badge/version-0.8.0-informational) ![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8) ![License](https://img.shields.io/badge/license-MIT-green)

Toolkit open-source (MIT) pra higiene de descadastro de e-mail. Duas partes:

1. **Lib Go** — parseia headers `List-Unsubscribe` (RFC 2369) e `List-Unsubscribe-Post` (RFC 8058) pra determinar como um remetente pode ser descadastrado. Zero dependências externas.
2. **CLI** (`listunsub-cli`) — conecta na sua caixa de entrada, escaneia, e lista cada remetente junto com se ele suporta unsubscribe de um clique só.

## Por que?

- **Pra desenvolvedores**: tira o trabalho de parsear header de unsubscribe na mão ao construir qualquer coisa relacionada a e-mail.
- **Pra usuários técnicos**: dá visibilidade de quais newsletters/remetentes dá pra descadastrar de forma limpa sem vasculhar e-mail por e-mail.

## Privacidade

Tudo roda localmente. Credenciais nunca saem da sua máquina. OAuth do Google (vê consentimento, nunca sua senha). Token guardado no keychain do SO. Sem backend, sem banco de dados, sem coleta de dado.

## Instalação

### Lib

```bash
go get github.com/dinaerteneto/listunsub
```

### CLI

```bash
go install github.com/dinaerteneto/listunsub/cmd/listunsub-cli@latest
```

Ou clone e build local:

```bash
git clone https://github.com/dinaerteneto/listunsub.git
cd listunsub/cmd/listunsub-cli
go build -o listunsub-cli .
```

## Uso — Lib

```go
package main

import (
    "fmt"
    "log"

    "github.com/dinaerteneto/listunsub"
)

func main() {
    listUnsub := "<mailto:unsub@substack.com>, <https://example.substack.com/unsubscribe>"
    listUnsubPost := "List-Unsubscribe=One-Click"

    result, err := listunsub.Parse(listUnsub, listUnsubPost)
    if err != nil {
        log.Fatalf("parse failed: %v", err)
    }

    fmt.Printf("Mailto URI: %s\n", result.MailtoURI)
    fmt.Printf("HTTP URL:   %s\n", result.HTTPURL)
    fmt.Printf("One-click:  %v\n", result.SupportsOneClick)
}
```

## Uso — CLI

### Pré-requisito: Credenciais OAuth do Google

O CLI precisa de um Client ID e Client Secret do Google Cloud pra completar o fluxo OAuth.

1. Acesse [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. Crie um projeto (ou selecione um existente)
3. Vá em **APIs e Serviços** → **Biblioteca** → busque **"Gmail API"** → **Ativar**
4. Vá em **Credenciais** → **Criar credenciais** → **ID do cliente OAuth**
5. Tipo de aplicativo: **Aplicativo para computador** (Desktop app)
6. Dê um nome (ex: `listunsub-cli`) e clique em **Criar**
7. Copie o **Client ID** e **Client Secret** da tela de credenciais
8. Vá em **Público-alvo** (Audience) → seção **Usuários de teste** → **Add users** → adicione seu e-mail Gmail

> **Por quê o passo 8?** Enquanto o app OAuth estiver em modo **Testing** (padrão pra projeto novo), só e-mails cadastrados como usuários de teste conseguem logar. Sem esse passo o navegador mostra `Erro 403: access_denied` — "app não concluiu o processo de verificação do Google". Não precisa submeter o app pra verificação completa do Google; modo Testing aceita até 100 usuários de teste sem isso.

Exporte as variáveis no terminal:

```bash
export LISTUNSUB_GMAIL_CLIENT_ID="seu-client-id-aqui"
export LISTUNSUB_GMAIL_CLIENT_SECRET="seu-client-secret-aqui"
```

### 1. Conectar conta Gmail

```bash
listunsub-cli setup
```

O wizard pede seu e-mail Gmail, abre o navegador pro consentimento OAuth, testa a conexão, e guarda a credencial no keychain do SO.

### 2. Listar remetentes

```bash
listunsub-cli list
```

Mostra tabela com remetente, quantidade de e-mails, e suporte a one-click unsubscribe.

```
Sender                      Messages  One-Click
------                      --------  ---------
news@substack.com           42        Yes
alerts@mailchimp.com        15        No
noreply@sendgrid.net        8         Yes
```

Flags opcionais:
- `--email` — escolhe qual conta escanear (default: primeira configurada)
- `--show-links` — mostra URLs/mailto de unsubscribe
- `-v`, `--verbose` — mostra progresso do scan (página e mensagens processadas), útil em inbox grande
- `-o`, `--output` — salva o resultado em JSON no caminho informado (sender, contagem, one-click, mailto/http)
- `-d`, `--output-dir` — diretório de saída para salvamento incremental (default `./output/`)
- `-q`, `--query` — consulta de busca do Gmail (default `has:unsubscribe`)
- `--start-page N` — começa a varredura da página N (1-based)
- `--stop-page M` — para após a página M
- `--scan-all` — ignora filtro de busca, varre todas as mensagens

```bash
# Scan incremental com progresso e salvamento em JSON
listunsub-cli list -v -o unsubscribes.json

# Scan com filtro customizado
listunsub-cli list -q "from:(newsletter OR noreply)" -v

# Scan de um intervalo específico de páginas
listunsub-cli list --start-page 10 --stop-page 20 -v
```

#### Salvamento Incremental

Quando você usa `-v` (verbose), o `list` salva automaticamente os resultados em diretórios timestampados:

```
output/
└── run-20260723-143022/
    ├── manifest.json       # metadados da execução
    ├── page-001.json       # senders da página 1
    ├── page-002.json       # senders da página 2
    └── ...
```

Se o processo for interrompido, o progresso já está salvo. Para retomar:

```bash
# Auto-resume: continua de onde parou (últimas 24h)
listunsub-cli list -v

# Ou retome manualmente de uma página específica
listunsub-cli list --start-page 51 -v
```

### 3. Gerenciar contas

```bash
# Ver contas conectadas
listunsub-cli config list

# Remover uma conta
listunsub-cli config remove user@gmail.com
```

### 4. Descadastrar de um remetente

```bash
# Dry-run (padrão): mostra o que seria enviado
listunsub-cli unsubscribe news@substack.com

# Executar o unsubscribe real
listunsub-cli unsubscribe news@substack.com --execute

# Forçar método específico
listunsub-cli unsubscribe news@substack.com --method=http
listunsub-cli unsubscribe news@substack.com --method=mailto
```

O comando busca os headers do remetente, detecta o método de unsubscribe (HTTP one-click ou mailto), e pergunta confirmação antes de executar. Dry-run é o padrão pra evitar acidentes.

#### Batch Unsubscribe

Para descadastrar múltiplos remetentes de uma vez, use os JSONs gerados pelo `list`:

```bash
# Dry-run batch: mostra o que faria (sem executar)
listunsub-cli unsubscribe --from-latest-run

# Executar batch com confirmação individual
listunsub-cli unsubscribe --from-latest-run --execute

# Executar batch sem confirmação (modo silencioso)
listunsub-cli unsubscribe --from-latest-run --execute --yes

# De um arquivo JSON específico
listunsub-cli unsubscribe --from-json output/run-*/page-001.json --execute --yes
```

O batch mode:
- Lê senders diretamente dos JSONs (sem re-chamar a API do Gmail)
- Rate limiting: max 5 requests concorrentes + delay de 200ms
- Backoff exponencial em caso de rate limit (429)
- Verifica resposta HTTP (status + keywords no body)
- Output com progresso: `[1/42] sender ✓ http (200)`
- Resumo final: `Done: 38 succeeded, 3 failed, 1 skipped`

### 5. Limpar e-mails dos remetentes

Para remover todos os e-mails dos remetentes escaneados, use o comando `clean`:

```bash
# Dry-run (padrão): mostra quantos e-mails seriam movidos para a lixeira
listunsub-cli clean --from-latest-run

# Executar a limpeza real
listunsub-cli clean --from-latest-run --execute

# Executar sem confirmação (modo silencioso)
listunsub-cli clean --from-latest-run --execute --yes

# De um arquivo JSON específico
listunsub-cli clean --from-json output/run-*/page-001.json --execute --yes
```

O comando `clean`:
- Busca todos os e-mails de cada sender usando a API do Gmail
- Move os e-mails para a **Lixeira** (recuperável por 30 dias)
- Rate limiting: max 5 requests concorrentes + delay de 200ms
- Output com progresso: `[1/42] sender ✓ 15/15 trashed`
- Resumo final: `Done: 38 succeeded, 3 failed, 1 skipped`

> **Nota**: O escopo `gmail.modify` é necessário para esta funcionalidade. Se você nunca autorizou este escopo, rode `listunsub-cli setup --email <email>` para re-autorizar.

### Rodada real

`list -v` seguido de `clean --execute` numa caixa pessoal com anos de inscrições esquecidas (nomes de remetentes anonimizados):

![listunsub-cli encontrando 55.214 mensagens em 340 remetentes, e movendo tudo pra lixeira](assets/terminal-demo.png)

### 6. Adicionando um Novo Adapter

O CLI usa o padrão **Adapter** com uma interface `MailSource` que abstrai o provedor de e-mail. Adicionar suporte a um novo provedor (Outlook, Yahoo, IMAP genérico) requer apenas:

1. Criar um novo arquivo em `cmd/listunsub-cli/adapters/`
2. Implementar a interface `MailSource`
3. Registrar no `factory.go`

### Passo 1: Criar o Adapter

```go
// cmd/listunsub-cli/adapters/outlook.go
package adapters

import (
    "context"
    "fmt"
)

// OutlookAdapter implements MailSource for Outlook/Hotmail via IMAP.
type OutlookAdapter struct {
    email string
    store keychain.Store
    // ... campos de conexão IMAP
}

// NewOutlookAdapter cria um novo adapter Outlook.
func NewOutlookAdapter(email string, store keychain.Store) *OutlookAdapter {
    return &OutlookAdapter{email: email, store: store}
}

// Fetch implementa MailSource.
func (o *OutlookAdapter) Fetch(ctx context.Context, targetSenders []string, opts *FetchOptions) ([]RawHeaders, error) {
    // 1. Conectar via IMAP usando credenciais do keychain
    // 2. Buscar mensagens com headers List-Unsubscribe
    // 3. Respeitar opts.StartPage, opts.StopPage, opts.SearchQuery
    // 4. Chamar opts.OnPageComplete se fornecido
    // 5. Retornar []RawHeaders
    return nil, fmt.Errorf("not yet implemented")
}
```

### Passo 2: Registrar no Factory

```go
// cmd/listunsub-cli/adapters/factory.go
func New(email string, store keychain.Store) (MailSource, error) {
    // ... validação de email ...

    domain := strings.ToLower(email[at+1:])

    switch domain {
    case "gmail.com":
        return NewGmailAdapter(email, store), nil
    case "outlook.com", "hotmail.com":
        return NewOutlookAdapter(email, store), nil  // ← novo
    default:
        return nil, fmt.Errorf("provider for %q not supported", domain)
    }
}
```

### Passo 3: Testar

```go
// cmd/listunsub-cli/adapters/outlook_test.go
func TestOutlookAdapter_Fetch(t *testing.T) {
    // Mock IMAP connection, test header extraction
}
```

**Pronto.** O CLI agora suporta Outlook sem nenhuma mudança nos comandos `setup`, `list`, ou `config`. O padrão adapter isola completamente a lógica de provedor.

## Estrutura do Projeto

```
listunsub/
├── go.mod                          # módulo da lib (zero deps externas)
├── listunsub.go                    # Parse, ParseOneClickPost, Result
├── errors.go                       # ErrEmptyHeader, ErrMalformedHeader
├── listunsub_test.go               # testes table-driven
├── testdata/                       # fixtures anonimizadas
│   ├── substack/
│   ├── mailchimp/
│   └── sendgrid/
├── examples/basic/main.go          # exemplo de uso da lib
├── output/                         # salvamento incremental (gerado pelo list)
│   └── run-YYYYMMDD-HHMMSS/
│       ├── manifest.json
│       └── page-NNN.json
├── cmd/listunsub-cli/              # módulo do CLI (go.mod isolado)
│   ├── main.go                     # bootstrap cobra
│   ├── commands/                   # setup, list, config, unsubscribe
│   ├── usecases/                   # ListUseCase, SetupUseCase, UnsubscribeUseCase
│   ├── adapters/                   # MailSource, factory, GmailAdapter
│   ├── config/                     # config YAML
│   ├── keychain/                   # wrapper go-keyring
│   └── anonymize/                  # scrub de dado pessoal (dev-only)
```

## Escopo do MVP

- **Só Gmail** — provedores IMAP (Outlook, Hotmail, Yahoo) ficam pra Fase 2.
- **Detecção + execução** — o CLI detecta capacidade de unsubscribe E executa o descadastro (HTTP one-click RFC 8058 ou mailto).
- **Salvamento incremental** — resultados salvos página a página, com auto-resume.
- **Batch unsubscribe** — descadastra múltiplos remetentes de uma vez a partir dos JSONs.
- **Público técnico** — assume conforto com ferramenta de linha de comando.

## Apoie este projeto

Este projeto é open-source, licença MIT. Se te economizou tempo, um cafézinho ajuda a manter a manutenção:

**Pix:** `dinaerteneto@gmail.com`

## Licença

MIT. Ver [LICENSE](LICENSE).
