package server

type IntegrationPackage struct {
	ID         string `json:"id"`
	Version    string `json:"version"`
	Name       string `json:"name"`
	ShortText  string `json:"shortText"`
	Vendor     string `json:"vendor"`
	Mode       string `json:"mode"`
	CreatedBy  string `json:"createdBy"`
	CreatedAt  string `json:"createdAt"`
	ModifiedBy string `json:"modifiedBy"`
	ModifiedAt string `json:"modifiedAt"`
}

type IntegrationFlow struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	PackageID   string `json:"packageId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   string `json:"createdBy"`
	CreatedAt   string `json:"createdAt"`
	ModifiedBy  string `json:"modifiedBy"`
	ModifiedAt  string `json:"modifiedAt"`
}

type ValueMapping struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	PackageID   string `json:"packageId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type MessageMapping struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	PackageID   string `json:"packageId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ScriptCollection struct {
	ID          string `json:"id"`
	Version     string `json:"version"`
	PackageID   string `json:"packageId"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type IntegrationRuntimeArtifact struct {
	ID         string `json:"id"`
	Version    string `json:"version"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	DeployedBy string `json:"deployedBy"`
	DeployedAt string `json:"deployedAt"`
	Status     string `json:"status"`
}

type MessageProcessingLog struct {
	MessageGuid            string                 `json:"messageGuid"`
	CorrelationId          string                 `json:"correlationId"`
	IntegrationFlowId      string                 `json:"integrationFlowId"`
	Status                 string                 `json:"status"`
	LogStart               string                 `json:"logStart"`
	LogEnd                 string                 `json:"logEnd"`
	LogLevel               string                 `json:"logLevel"`
	CustomStatus           string                 `json:"customStatus"`
	Sender                 string                 `json:"sender"`
	Receiver               string                 `json:"receiver"`
	ApplicationMessageType string                 `json:"applicationMessageType"`
	PredecessorMessageGuid string                 `json:"predecessorMessageGuid"`
	CustomHeaderProperties []CustomHeaderProperty `json:"customHeaderProperties,omitempty"`
}

type CustomHeaderProperty struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ConfigurationParameter struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	DataType    string `json:"dataType"`
	Description string `json:"description"`
}

type JMSQueue struct {
	Name         string        `json:"name"`
	NumOfMsgs    string        `json:"numOfMsgs"`
	Size         string        `json:"size"`
	Type         string        `json:"type"`
	State        string        `json:"state"`
	FillGrade    string        `json:"fillGrade"`
	Active       string        `json:"active"`
	Exclusive    string        `json:"exclusive"`
	JMSArtifacts []JMSArtifact `json:"jmsArtifacts,omitempty"`
}

type JMSArtifact struct {
	Name      string `json:"name"`
	ID        string `json:"id"`
	Direction string `json:"direction"`
	QueueName string `json:"queueName"`
}

type ServiceEndpoint struct {
	Name           string          `json:"name"`
	Id             string          `json:"id"`
	Title          string          `json:"title"`
	Version        string          `json:"version"`
	Summary        string          `json:"summary"`
	Description    string          `json:"description"`
	LastUpdated    string          `json:"lastUpdated"`
	Protocol       string          `json:"protocol"`
	EntryPoints    []EntryPoint    `json:"entryPoints"`
	ApiDefinitions []ApiDefinition `json:"apiDefinitions"`
}

type EntryPoint struct {
	Name string `json:"name"`
	Url  string `json:"url"`
	Type string `json:"type"`
}

type ApiDefinition struct {
	Url  string `json:"url"`
	Name string `json:"name"`
}

type DataStore struct {
	Name                    string `json:"name"`
	IntegrationFlow         string `json:"integrationFlow"`
	Type                    string `json:"type"`
	Visibility              string `json:"visibility"`
	NumberOfMessages        string `json:"numberOfMessages"`
	NumberOfOverdueMessages string `json:"numberOfOverdueMessages"`
}

type KeystoreEntry struct {
	Alias          string `json:"alias"`
	Hexalias       string `json:"hexalias"`
	KeyType        string `json:"keyType"`
	KeySize        string `json:"keySize"`
	ValidNotBefore string `json:"validNotBefore"`
	ValidNotAfter  string `json:"validNotAfter"`
}

