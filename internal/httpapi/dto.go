package httpapi

type createRequest struct {
	ProjectID int64  `json:"project_id" binding:"required,gt=0"`
	Title     string `json:"title" binding:"required"`
	Priority  int16  `json:"priority" binding:"required,min=1,max=3"`
}
type updateRequest struct {
	Title    string `json:"title" binding:"required"`
	Status   string `json:"status" binding:"required,oneof=new done"`
	Priority int16  `json:"priority" binding:"required,min=1,max=3"`
}
