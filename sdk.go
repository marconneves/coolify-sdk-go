package coolify_sdk

import (
	"context"
	"net/http"

	client "github.com/marconneves/coolify-sdk-go/client"

	application "github.com/marconneves/coolify-sdk-go/application"
	cloudprovider "github.com/marconneves/coolify-sdk-go/cloudprovider"
	config "github.com/marconneves/coolify-sdk-go/config"
	database "github.com/marconneves/coolify-sdk-go/database"
	deployment "github.com/marconneves/coolify-sdk-go/deployment"
	destination "github.com/marconneves/coolify-sdk-go/destination"
	gitapp "github.com/marconneves/coolify-sdk-go/gitapp"
	notification "github.com/marconneves/coolify-sdk-go/notification"
	s3storage "github.com/marconneves/coolify-sdk-go/s3storage"
	security "github.com/marconneves/coolify-sdk-go/security"
	server "github.com/marconneves/coolify-sdk-go/server"
	service "github.com/marconneves/coolify-sdk-go/service"
	tag "github.com/marconneves/coolify-sdk-go/tag"
)

// Sdk is the entry point of the Coolify API (v4, /api/v1).
type Sdk struct {
	Client client.Client

	Api           *ApiInstance
	Team          *TeamInstance
	Server        *server.ServerInstance
	PrivateKey    *PrivateKeyInstance
	Project       *ProjectInstance
	Database      *database.DatabaseInstance
	Application   *application.ApplicationInstance
	Service       *service.ServiceInstance
	Deployment    *deployment.DeploymentInstance
	Destination   *destination.DestinationInstance
	Tag           *tag.TagInstance
	S3Storage     *s3storage.S3StorageInstance
	GitApp        *gitapp.GitAppInstance
	Notification  *notification.NotificationInstance
	Security      *security.SecurityInstance
	CloudProvider *cloudprovider.CloudProviderInstance
	// Config manages configuration as code (Coolify 4.8+).
	Config *config.ConfigInstance
}

// Init creates an Sdk for the Coolify instance at hostname
// (e.g. "https://coolify.example.com") authenticated with apiToken.
//
// Options configure retries, the User-Agent, a request hook and the
// *http.Client:
//
//	sdk := coolify_sdk.Init(host, token,
//		client.WithRetryPolicy(client.RetryPolicy{}), // no retries
//		client.WithRequestHook(func(ctx context.Context, e client.RequestEvent) { log.Println(e.Method, e.Path, e.StatusCode) }),
//	)
func Init(hostname string, apiToken string, opts ...client.Option) *Sdk {
	return newSdk(client.New(hostname, apiToken, opts...))
}

// InitWithHTTPClient is like Init but uses the given *http.Client.
func InitWithHTTPClient(hostname string, apiToken string, httpClient *http.Client, opts ...client.Option) *Sdk {
	return newSdk(client.New(hostname, apiToken, append([]client.Option{client.WithHTTPClient(httpClient)}, opts...)...))
}

func newSdk(cl *client.Client) *Sdk {
	sdk := &Sdk{}
	sdk.Client = *cl
	c := &sdk.Client

	sdk.Api = &ApiInstance{client: c}
	sdk.Team = &TeamInstance{client: c}
	sdk.Server = server.NewServer(c)
	sdk.Database = database.NewDatabaseInstance(c)
	sdk.PrivateKey = &PrivateKeyInstance{client: c}
	sdk.Project = &ProjectInstance{client: c}
	sdk.Application = application.NewApplicationInstance(c)
	sdk.Service = service.NewService(c)
	sdk.Deployment = deployment.NewDeployment(c)
	sdk.Destination = destination.NewDestination(c)
	sdk.Tag = tag.NewTag(c)
	sdk.S3Storage = s3storage.NewS3Storage(c)
	sdk.GitApp = gitapp.NewGitApp(c)
	sdk.Notification = notification.NewNotification(c)
	sdk.Security = security.NewSecurity(c)
	sdk.CloudProvider = cloudprovider.NewCloudProvider(c)
	sdk.Config = config.NewConfig(c)

	return sdk
}

// Health checks the instance health. It returns "OK" when healthy; Coolify
// answers 503 while database migrations are running.
//
// GET /api/v1/health
func (c *Sdk) Health(ctx context.Context) (string, error) {
	var out string
	if err := c.Client.Do(ctx, "GET", "health", nil, nil, &out); err != nil {
		return "", err
	}
	return out, nil
}

// HeathCheck returns "success" when the instance is healthy.
//
// Deprecated: use Health.
func (c *Sdk) HeathCheck() (*string, error) {
	out, err := c.Health(context.Background())
	if err != nil {
		return nil, err
	}
	res := "failure"
	if out == "OK" {
		res = "success"
	}
	return &res, nil
}
