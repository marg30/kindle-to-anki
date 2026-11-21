package api

type Job struct {
	ID       string
	Status   string
	Progress Progress
	Report   Report
	Error    string
}

type JobManager struct {
}

func (m *JobManager) StartJob() {

}

func (m *JobManager) GetJob() {

}

func (m *JobManager) StreamJobEvents() {

}

func (m *JobManager) DownloadExport() {

}
