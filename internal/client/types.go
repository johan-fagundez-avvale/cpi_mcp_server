package client

type IntegrationPackage struct {
	ID                string `json:"Id"`
	Version           string `json:"Version"`
	Name              string `json:"Name"`
	ShortText         string `json:"ShortText"`
	Description       string `json:"Description"`
	Vendor            string `json:"Vendor"`
	PartnerContent    bool   `json:"PartnerContent"`
	Mode              string `json:"Mode"`
	UpdateAvailable   bool   `json:"UpdateAvailable"`
	SupportedPlatform string `json:"SupportedPlatform"`
	Products          string `json:"Products"`
	Keywords          string `json:"Keywords"`
	Countries         string `json:"Countries"`
	Industries        string `json:"Industries"`
	LineOfBusiness    string `json:"LineOfBusiness"`
	ResourceID        string `json:"ResourceId"`
	CreatedBy         string `json:"CreatedBy"`
	CreationDate      string `json:"CreationDate"`
	ModifiedBy        string `json:"ModifiedBy"`
	ModifiedDate      string `json:"ModifiedDate"`
}

type IntegrationFlow struct {
	ID          string `json:"Id"`
	Version     string `json:"Version"`
	PackageID   string `json:"PackageId"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
	Sender      string `json:"Sender"`
	Receiver    string `json:"Receiver"`
	CreatedBy   string `json:"CreatedBy"`
	CreatedAt   string `json:"CreatedAt"`
	ModifiedBy  string `json:"ModifiedBy"`
	ModifiedAt  string `json:"ModifiedAt"`
}

type ValueMapping struct {
	ID          string `json:"Id"`
	Version     string `json:"Version"`
	PackageID   string `json:"PackageId"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

type MessageMapping struct {
	ID          string `json:"Id"`
	Version     string `json:"Version"`
	PackageID   string `json:"PackageId"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

type ScriptCollection struct {
	ID          string `json:"Id"`
	Version     string `json:"Version"`
	PackageID   string `json:"PackageId"`
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

type IntegrationRuntimeArtifact struct {
	ID         string `json:"Id"`
	Version    string `json:"Version"`
	Name       string `json:"Name"`
	Type       string `json:"Type"`
	DeployedBy string `json:"DeployedBy"`
	DeployedOn string `json:"DeployedOn"`
	Status     string `json:"Status"`
}

type CustomHeaderProperty struct {
	ID    string `json:"Id"`
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

type ConfigurationParameter struct {
	ParameterKey   string `json:"ParameterKey"`
	ParameterValue string `json:"ParameterValue"`
	DataType       string `json:"DataType"`
	Description    string `json:"Description"`
}

type MessageProcessingLog struct {
	MessageGuid            string `json:"MessageGuid"`
	CorrelationId          string `json:"CorrelationId"`
	ApplicationMessageType string `json:"ApplicationMessageType"`
	IntegrationFlowName    string `json:"IntegrationFlowName"`
	Status                 string `json:"Status"`
	Sender                 string `json:"Sender"`
	Receiver               string `json:"Receiver"`
	LogStart               string `json:"LogStart"`
	LogEnd                 string `json:"LogEnd"`
	LogLevel               string `json:"LogLevel"`
	CustomStatus           string `json:"CustomStatus"`
	CustomHeaderProperties struct {
		Results []CustomHeaderProperty `json:"results"`
	} `json:"CustomHeaderProperties"`
}

// Queue represents a JMS queue in SAP Cloud Integration.
type Queue struct {
	Name       string `json:"Name"`
	NumbOfMsgs string `json:"NumbOfMsgs"` // "0"
	Size       string `json:"Size"`       // "0"
	Type       string `json:"Type"`       // "0"
	State      string `json:"State"`      // "0"
	FillGrade  string `json:"FillGrade"`  // "0"
	Active     string `json:"Active"`     // "1"
	Exclusive  string `json:"Exclusive"`  // "0"
	Artifacts  struct {
		Deferred struct {
			URI string `json:"uri"`
		} `json:"__deferred"`
	} `json:"Artifacts"`
}

// JMSArtifact represents an artifact associated with a JMS queue.
type JMSArtifact struct {
	Name      string `json:"Name"`
	ID        string `json:"Id"`
	Direction string `json:"Direction"` // "3"
	QueueName string // Custom field to store the queue name this artifact belongs to
}

type ServiceEndpoint struct {
	Name           string         `json:"Name"`
	Id             string         `json:"Id"`
	Title          string         `json:"Title"`
	Version        string         `json:"Version"`
	Summary        string         `json:"Summary"`
	Description    string         `json:"Description"`
	LastUpdated    string         `json:"LastUpdated"`
	Protocol       string         `json:"Protocol"`
	EntryPoints    EntryPoints    `json:"EntryPoints"`
	ApiDefinitions ApiDefinitions `json:"ApiDefinitions"`
}

type EntryPoints struct {
	Results []EntryPoint `json:"results"`
}

type EntryPoint struct {
	Name string `json:"Name"`
	Url  string `json:"Url"`
	Type string `json:"Type"`
}

type ApiDefinitions struct {
	Results []ApiDefinition `json:"results"`
}
type ApiDefinition struct {
	Url  string `json:"Url"`
	Name string `json:"Name"`
}

type DataStore struct {
	DataStoreName           string `json:"DataStoreName"`
	IntegrationFlow         string `json:"IntegrationFlow"`
	Type                    string `json:"Type"`
	Visibility              string `json:"Visibility"`
	NumberOfMessages        string `json:"NumberOfMessages"`
	NumberOfOverdueMessages string `json:"NumberOfOverdueMessages"`
	Entries                 struct {
		Deferred struct {
			URI string `json:"uri"`
		} `json:"__deferred"`
	} `json:"Entries"`
}

type LogFile struct {
	Name         string `json:"Name"`
	Application  string `json:"Application"`
	LastModified string `json:"LastModified"`
	LogFileType  string `json:"LogFileType"`
	Size         string `json:"Size"`
}
