package server

import (
	"fmt"
	"cpi-mcp-server/internal/client"
)

func convert[I any, O any](input []I, converter func(I) O) []O {
	output := make([]O, len(input))
	for i, value := range input {
		output[i] = converter(value)
	}

	return output
}

func convertIntegrationPackage(integrationPackage client.IntegrationPackage) IntegrationPackage {
	return IntegrationPackage{
		ID:         integrationPackage.ID,
		Version:    integrationPackage.Version,
		Name:       integrationPackage.Name,
		ShortText:  integrationPackage.ShortText,
		Vendor:     integrationPackage.Vendor,
		Mode:       integrationPackage.Mode,
		CreatedBy:  integrationPackage.CreatedBy,
		CreatedAt:  integrationPackage.CreationDate,
		ModifiedBy: integrationPackage.ModifiedBy,
		ModifiedAt: integrationPackage.ModifiedDate,
	}
}

func convertIntegrationFlow(integrationFlow client.IntegrationFlow) IntegrationFlow {
	return IntegrationFlow{
		ID:          integrationFlow.ID,
		Version:     integrationFlow.Version,
		PackageID:   integrationFlow.PackageID,
		Name:        integrationFlow.Name,
		Description: integrationFlow.Description,
		CreatedBy:   integrationFlow.CreatedBy,
		CreatedAt:   integrationFlow.CreatedAt,
		ModifiedBy:  integrationFlow.ModifiedBy,
		ModifiedAt:  integrationFlow.ModifiedAt,
	}
}

func convertValueMapping(valueMapping client.ValueMapping) ValueMapping {
	return ValueMapping{
		ID:          valueMapping.ID,
		Version:     valueMapping.Version,
		PackageID:   valueMapping.PackageID,
		Name:        valueMapping.Name,
		Description: valueMapping.Description,
	}
}

func convertMessageMapping(messageMapping client.MessageMapping) MessageMapping {
	return MessageMapping{
		ID:          messageMapping.ID,
		Version:     messageMapping.Version,
		PackageID:   messageMapping.PackageID,
		Name:        messageMapping.Name,
		Description: messageMapping.Description,
	}
}

func convertScriptCollection(scriptCollection client.ScriptCollection) ScriptCollection {
	return ScriptCollection{
		ID:          scriptCollection.ID,
		Version:     scriptCollection.Version,
		PackageID:   scriptCollection.PackageID,
		Name:        scriptCollection.Name,
		Description: scriptCollection.Description,
	}
}

func convertIntegrationRuntimeArtifact(integrationRuntimeArtifact client.IntegrationRuntimeArtifact) IntegrationRuntimeArtifact {
	return IntegrationRuntimeArtifact{
		ID:         integrationRuntimeArtifact.ID,
		Version:    integrationRuntimeArtifact.Version,
		Name:       integrationRuntimeArtifact.Name,
		Type:       integrationRuntimeArtifact.Type,
		Status:     integrationRuntimeArtifact.Status,
		DeployedBy: integrationRuntimeArtifact.DeployedBy,
		DeployedAt: integrationRuntimeArtifact.DeployedOn,
	}
}

func convertMessageProcessingLog(messageProcessingLog client.MessageProcessingLog) MessageProcessingLog {
	customHeaders := make([]CustomHeaderProperty, len(messageProcessingLog.CustomHeaderProperties.Results))
	for i, prop := range messageProcessingLog.CustomHeaderProperties.Results {
		customHeaders[i] = CustomHeaderProperty{
			Name:  prop.Name,
			Value: prop.Value,
		}
	}

	return MessageProcessingLog{
		MessageGuid:            messageProcessingLog.MessageGuid,
		CorrelationId:          messageProcessingLog.CorrelationId,
		ApplicationMessageType: messageProcessingLog.ApplicationMessageType,
		IntegrationFlowId:      messageProcessingLog.IntegrationFlowName,
		Status:                 messageProcessingLog.Status,
		Sender:                 messageProcessingLog.Sender,
		Receiver:               messageProcessingLog.Receiver,
		LogStart:               messageProcessingLog.LogStart,
		LogEnd:                 messageProcessingLog.LogEnd,
		LogLevel:               messageProcessingLog.LogLevel,
		CustomStatus:           messageProcessingLog.CustomStatus,
		CustomHeaderProperties: customHeaders,
	}
}

func convertConfigurationParameter(config client.ConfigurationParameter) ConfigurationParameter {
	return ConfigurationParameter{
		Key:         config.ParameterKey,
		Value:       config.ParameterValue,
		DataType:    config.DataType,
		Description: config.Description,
	}
}

func convertJMSQueue(clientQueue client.Queue, clientArtifacts []client.JMSArtifact) JMSQueue {
	serverArtifacts := make([]JMSArtifact, 0)
	for _, art := range clientArtifacts {
		if art.QueueName == clientQueue.Name {
			serverArtifacts = append(serverArtifacts, convertJMSArtifact(art))
		}
	}

	return JMSQueue{
		Name:         clientQueue.Name,
		NumOfMsgs:    clientQueue.NumbOfMsgs,
		Size:         clientQueue.Size,
		Type:         clientQueue.Type,
		State:        clientQueue.State,
		FillGrade:    clientQueue.FillGrade,
		Active:       clientQueue.Active,
		Exclusive:    clientQueue.Exclusive,
		JMSArtifacts: serverArtifacts,
	}
}

func convertJMSArtifact(clientArtifact client.JMSArtifact) JMSArtifact {
	return JMSArtifact{
		Name:      clientArtifact.Name,
		ID:        clientArtifact.ID,
		Direction: clientArtifact.Direction,
		QueueName: clientArtifact.QueueName,
	}
}

func convertServiceEndpoint(serviceEndpoint client.ServiceEndpoint) ServiceEndpoint {
	entryPoints := make([]EntryPoint, len(serviceEndpoint.EntryPoints.Results))
	for i, ep := range serviceEndpoint.EntryPoints.Results {
		entryPoints[i] = convertEntryPoint(ep)
	}

	apiDefinitions := make([]ApiDefinition, len(serviceEndpoint.ApiDefinitions.Results))
	for i, ad := range serviceEndpoint.ApiDefinitions.Results {
		apiDefinitions[i] = convertApiDefinition(ad)
	}

	return ServiceEndpoint{
		Name:           serviceEndpoint.Name,
		Id:             serviceEndpoint.Id,
		Title:          serviceEndpoint.Title,
		Version:        serviceEndpoint.Version,
		Summary:        serviceEndpoint.Summary,
		Description:    serviceEndpoint.Description,
		LastUpdated:    serviceEndpoint.LastUpdated,
		Protocol:       serviceEndpoint.Protocol,
		EntryPoints:    entryPoints,
		ApiDefinitions: apiDefinitions,
	}
}

func convertEntryPoint(entryPoint client.EntryPoint) EntryPoint {
	return EntryPoint{
		Name: entryPoint.Name,
		Url:  entryPoint.Url,
		Type: entryPoint.Type,
	}
}

func convertApiDefinition(apiDefinition client.ApiDefinition) ApiDefinition {
	return ApiDefinition{
		Url:  apiDefinition.Url,
		Name: apiDefinition.Name,
	}
}

func convertDataStore(dataStore client.DataStore) DataStore {
	return DataStore{
		Name:                    dataStore.DataStoreName,
		IntegrationFlow:         dataStore.IntegrationFlow,
		Type:                    dataStore.Type,
		Visibility:              dataStore.Visibility,
		NumberOfMessages:        dataStore.NumberOfMessages,
		NumberOfOverdueMessages: dataStore.NumberOfOverdueMessages,
	}
}

func convertKeystoreEntry(entry client.KeystoreEntry) KeystoreEntry {
	return KeystoreEntry{
		Alias:          entry.Alias,
		Hexalias:       entry.Hexalias,
		KeyType:        entry.KeyType,
		KeySize:        fmt.Sprintf("%v", entry.KeySize),
		ValidNotBefore: entry.ValidNotBefore,
		ValidNotAfter:  entry.ValidNotAfter,
	}
}

