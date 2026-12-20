# Coolify SDK for Go

SDK em Go para a API do [Coolify](https://coolify.io/) v4 (`/api/v1`). Usado pelo
[Terraform Provider Coolify](https://github.com/marconneves/terraform-provider-coolify).

Cobre **todas as 373 operações** da documentação mais recente do Coolify:

- o OpenAPI da **v4.8.0-rc.2** (`internal/codegen/openapi.json`), que é a doc mais nova
  publicada (a branch `next`);
- e tudo o que a última estável, a **v4.7.13** (`internal/codegen/openapi-4.7.13.json`),
  tem e a 4.8 tirou. Por exemplo, os parâmetros `since`/`until` dos logs continuam
  disponíveis, marcados na doc do campo.

Os métodos que só existem a partir da 4.8 dizem `Requires Coolify 4.8.0-rc.2 or later` no
godoc; numa instância 4.7 eles respondem 404. O teste `tests/coverage_test.go` falha se
alguma operação dos dois documentos ficar sem método.

- Documentação da API: <https://coolify.io/docs/api-reference>
- OpenAPI: <https://github.com/coollabsio/coolify/blob/v4.x/openapi.json>

## Instalação

```bash
go get github.com/marconneves/coolify-sdk-go
```

## Uso

```go
package main

import (
	"context"
	"fmt"

	coolify "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
	"github.com/marconneves/coolify-sdk-go/client"
)

func main() {
	ctx := context.Background()
	sdk := coolify.Init("https://coolify.example.com", "seu-token")

	apps, err := sdk.Application.List(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(*apps), "aplicações")

	tag := "v2"
	err = sdk.Application.Update(ctx, "app-uuid", &application.UpdateApplicationDTO{DockerRegistryImageTag: &tag})
	if client.IsNotFound(err) {
		fmt.Println("aplicação não existe")
	} else if err != nil {
		fmt.Println(err) // coolify: PATCH /api/v1/applications/app-uuid returned 422 Unprocessable Entity: {"message":...}
	}
}
```

Para timeouts, proxies ou transportes próprios use `coolify.InitWithHTTPClient(host, token, httpClient)`.
Os campos opcionais dos DTOs são ponteiros; `coolify.Ptr("v2")` evita a variável auxiliar.

### Opções do client

```go
sdk := coolify.Init(host, token,
	client.WithRetryPolicy(client.RetryPolicy{MaxRetries: 5, MinWait: time.Second, MaxWait: 30 * time.Second}),
	client.WithUserAgent("meu-app/1.0"),
	client.WithRequestHook(func(ctx context.Context, e client.RequestEvent) {
		log.Printf("%s %s -> %d em %s (tentativa %d)", e.Method, e.Path, e.StatusCode, e.Duration, e.Attempt)
	}),
)
```

- **Retry** (padrão: 3 tentativas extras, backoff de 500ms a 10s, respeitando `Retry-After`):
  429 é repetido em qualquer verbo, porque o Coolify não processou o pedido. 502, 503, 504 e
  erros de rede só são repetidos em GET, PUT e DELETE. POST e PATCH nunca são repetidos
  nesses casos, para não disparar um deploy ou uma alteração duas vezes.
  `client.RetryPolicy{}` desliga o retry.
- **Hook**: chamado a cada tentativa, sem token e sem corpo, para log, métricas ou tracing.
- **User-Agent** padrão: `coolify-sdk-go/<versão>`.

### Listas filtradas e paginadas (4.8+)

```go
ctx, info := client.CaptureResponse(ctx)
apps, err := sdk.Application.ListWithParams(ctx, &application.ListParams{ProjectUUID: "p", Page: 1, PerPage: 50})
total, _ := info.TotalCount() // header X-Total-Count
```

`Database.ListWithParams` funciona igual, e as listas geradas (`Service.List`, execuções,
previews, vulnerabilidades) recebem `Page`/`PerPage` nos `Params`. Uma instância 4.7 ignora
os filtros e devolve tudo.

### Esperar um deploy

```go
res, err := sdk.Deployment.Deploy(ctx, &deployment.DeployParams{UUID: coolify.Ptr("app-uuid")})
// ...
ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
defer cancel()
err = sdk.Deployment.WaitAll(ctx, res, &deployment.WaitOptions{Interval: 5 * time.Second})
var failed *deployment.DeploymentFailedError
if errors.As(err, &failed) {
	fmt.Println(failed.Status, *failed.Deployment.Logs)
}
```

`Deployment.Wait(ctx, uuid, opts)` espera um deployment só e `OnUpdate` recebe cada estado.

### Uploads

`Application.UploadStaticSiteArchiveFile` (4.8+) e `Database.UploadImport` mandam o
arquivo em chunks no formato DropZone que o Coolify espera
(`client.UploadInChunks`, 8 MiB por chunk por padrão).

### Grupos da API

| Campo do `Sdk`   | Pacote          | Cobre |
|------------------|-----------------|-------|
| `Application`    | `application`   | aplicações (criação por repo público/privado, GitHub/Gitea App, deploy key, Dockerfile, imagem, site estático por arquivo), métricas, tráfego, exec, logs, envs, storages e backups de volume, tags, previews, scheduled tasks, DNS, rollback, clone, move/migrate, vulnerabilidades |
| `Database`       | `database`      | bancos (PostgreSQL, MySQL, MariaDB, Redis, KeyDB, Dragonfly, ClickHouse, MongoDB, SQLite, InfluxDB), métricas, backups, imports, envs, storages, tags, logs |
| `Service`        | `service`       | services, suas aplicações e bancos, envs, storages, tags, scheduled tasks, DNS |
| `Server`         | `server`        | servidores, métricas, exec, proxy, sentinel, log drains, docker cleanup, registries, cloudflare tunnel, envs compartilhadas, transferência entre instâncias |
| `Project`        | raiz            | projetos, ambientes, envs compartilhadas de projeto e ambiente |
| `Team`           | raiz            | times, membros, time do token, envs compartilhadas do time |
| `PrivateKey`     | raiz            | chaves SSH |
| `Api`            | raiz            | versão, health, desativar API, MCP, settings de e-mail, audit events, recursos, vulnerabilidades, zonas DNS, troca de token OIDC (4.8) |
| `Config`         | `config`        | configuração como código (4.8): config links, revisões, export, plan e templates de ambiente |
| `Deployment`     | `deployment`    | listar, consultar, disparar (`/deploy`), cancelar e esperar (`Wait`) deployments |
| `Destination`    | `destination`   | destinations (redes docker) |
| `Tag`            | `tag`           | tags |
| `S3Storage`      | `s3storage`     | storages S3 |
| `GitApp`         | `gitapp`        | GitHub, GitLab e Gitea apps |
| `Notification`   | `notification`  | canais de notificação do time |
| `Security`       | `security`      | integration tokens e secret managers |
| `CloudProvider`  | `cloudprovider` | tokens de cloud, cloud-init, Hetzner, DigitalOcean, Vultr, Hostinger |

Os schemas do OpenAPI ficam em `models`.

### Erros

Toda resposta fora de 2xx vira um `*client.APIError` com `StatusCode`, `Method`,
`Path`, o corpo cru (`Body`) e, quando o corpo é JSON, `Message`, `Detail` (`error`) e
`Errors` (erros de validação por campo). Use `errors.As` ou os atalhos
`client.IsNotFound(err)`, `client.IsUnauthorized(err)` e `client.StatusCode(err)`.

O Coolify responde **400** tanto para token inválido quanto para corpo vazio ou inválido
(`"Empty JSON."`). Por isso os métodos `Update` não enviam nada quando o DTO não tem
nenhum campo preenchido.

## Desenvolvimento

O código `zz_generated*.go` e `models/` é gerado a partir do OpenAPI:

```bash
go generate ./...   # python3 internal/codegen/gen.py && gofmt -w .
go test ./...
```

- `internal/codegen/openapi.json`: OpenAPI mais recente (hoje o da v4.8.0-rc.2).
- `internal/codegen/openapi-4.7.13.json`: última estável. O gerador mescla o que só existe
  nela e marca as operações novas (`SPEC_VERSION`/`PREV_VERSION` no `gen.py`).
- `internal/codegen/routes.txt`: operationId → pacote, receiver e nome do método. Operações
  marcadas `hand` são implementadas à mão (API histórica do SDK).
- `internal/codegen/dtos.txt` e `legacy_fields.json`: DTOs históricos regenerados a partir do
  spec, mantendo nome e tipo dos campos que já existiam (compatibilidade).
- Cada método gerado tem um teste `httptest` que confere verbo, rota, query, corpo JSON e a
  decodificação de um payload no formato do spec.

Testes contra uma instância real (somente leitura):

```bash
COOLIFY_HOST=https://coolify.example.com COOLIFY_TOKEN=... go test -tags integration ./tests/
```

## Licença

[MIT](LICENSE)
