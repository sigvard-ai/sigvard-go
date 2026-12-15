package sigvard

// DatasetStatus is the named view of a dataset's numeric Status (the Datasets service's DatasetStatus): 0 draft (the
// file was read; a run can train on it), 1 processing (an analysis was asked with an intent and waits for a reading in
// the Datasets portal), 2 analysed (that reading was saved; the service calls it Ready), 3 failed, 4 deleted, and the
// steps of the portal's guided reading: 5 profiling, 6 goalConfirmation, 7 datasetUnderstanding, 8 analysisPlanning. A
// number the SDK does not know yet reads as unknown. DatasetStatusOf names a number.
type DatasetStatus string

// The named statuses of a dataset.
const (
	DatasetStatusDraft                DatasetStatus = "draft"
	DatasetStatusProcessing           DatasetStatus = "processing"
	DatasetStatusAnalysed             DatasetStatus = "analysed"
	DatasetStatusFailed               DatasetStatus = "failed"
	DatasetStatusDeleted              DatasetStatus = "deleted"
	DatasetStatusProfiling            DatasetStatus = "profiling"
	DatasetStatusGoalConfirmation     DatasetStatus = "goalConfirmation"
	DatasetStatusDatasetUnderstanding DatasetStatus = "datasetUnderstanding"
	DatasetStatusAnalysisPlanning     DatasetStatus = "analysisPlanning"
	DatasetStatusUnknown              DatasetStatus = "unknown"
)

var datasetStatusNames = []DatasetStatus{
	DatasetStatusDraft,
	DatasetStatusProcessing,
	DatasetStatusAnalysed,
	DatasetStatusFailed,
	DatasetStatusDeleted,
	DatasetStatusProfiling,
	DatasetStatusGoalConfirmation,
	DatasetStatusDatasetUnderstanding,
	DatasetStatusAnalysisPlanning,
}

// DatasetStatusOf names a dataset's numeric status (DatasetView.Status); DatasetStatusUnknown for a number the SDK
// does not know yet.
func DatasetStatusOf(status int) DatasetStatus {
	if status < 0 || status >= len(datasetStatusNames) {
		return DatasetStatusUnknown
	}
	return datasetStatusNames[status]
}
