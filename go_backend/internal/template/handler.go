package template

import (
	"net/http"
	"resume_builder/common/constants"
	"resume_builder/common/utils"

	"github.com/gin-gonic/gin"
)

type TemplateData struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Category       string   `json:"category"`
	IsAtsOptimized bool     `json:"is_ats_optimized"`
	Tags           []string `json:"tags"`
}

var templates = []TemplateData{
	{ID: "ats_harvard", Name: "Harvard Ivy League ATS", Description: "Gold standard Ivy League academic & corporate format.", Category: "Ivy League", IsAtsOptimized: true, Tags: []string{"Ivy League Standard", "Top ATS Match", "Finance & Tech", "High Density"}},
	{ID: "ats_tech_minimal", Name: "Silicon Valley Tech ATS", Description: "FAANG & Silicon Valley engineering standard.", Category: "Tech & FAANG", IsAtsOptimized: true, Tags: []string{"Software Engineers", "Skills Matrix", "GitHub Links", "FAANG Standard"}},
	{ID: "ats_modern_clean", Name: "Modern Clean Minimalist ATS", Description: "Contemporary slate aesthetic with subtle section accents.", Category: "Modern Clean", IsAtsOptimized: true, Tags: []string{"Clean Slate", "High Scannability", "Modern Tech", "Universal Pass"}},
	{ID: "ats_executive", Name: "Executive Leadership & C-Suite", Description: "Outcome-driven executive format.", Category: "Executive", IsAtsOptimized: true, Tags: []string{"Executive & VP", "Milestone Driven", "Core Competencies", "Strategic Roles"}},
	{ID: "ats_data_fintech", Name: "Quant, Data & FinTech ATS", Description: "High-density layout for quants and data scientists.", Category: "FinTech & Quant", IsAtsOptimized: true, Tags: []string{"FinTech & Banking", "Data Science", "KPI Focused", "Quant Ready"}},
	{ID: "ats_compact", Name: "Compact 1-Page High-Density", Description: "Precision-engineered single-page format.", Category: "1-Page Compact", IsAtsOptimized: true, Tags: []string{"1-Page Guaranteed", "Recruiter Favorite", "Dense Layout", "Fast Parser"}},
	{ID: "ats_stanford", Name: "Stanford Academic & Research", Description: "Academic research layout highlighting publications.", Category: "Academic", IsAtsOptimized: true, Tags: []string{"Research & PhD", "Publications", "Grant Awards", "Academic Standard"}},
	{ID: "ats_professional", Name: "Corporate Professional ATS", Description: "Modern corporate aesthetic with refined typography.", Category: "Corporate", IsAtsOptimized: true, Tags: []string{"Corporate", "Divider Accents", "Clear Hierarchy", "Leadership"}},
	{ID: "ats_fresher", Name: "ATS Fresher & Early Career", Description: "Focused layout highlighting education and internships.", Category: "Fresher", IsAtsOptimized: true, Tags: []string{"Entry-Level", "Education Focus", "Skills-First", "Campus Hiring"}},
	{ID: "ats_experienced", Name: "Senior Career Progression ATS", Description: "Chronological multi-role career history format.", Category: "Experienced", IsAtsOptimized: true, Tags: []string{"Senior Level", "Impact-Driven", "Career Growth", "Multi-role"}},
	{ID: "ats_classic", Name: "ATS Classic Universal", Description: "Timeless single-column layout for all industries.", Category: "Classic", IsAtsOptimized: true, Tags: []string{"Single Column", "Universal", "Standard Margins", "99.9% ATS Pass"}},
}

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (h *Handler) GetTemplates(c *gin.Context) {
	utils.SendSuccess(c, http.StatusOK, constants.MsgSuccess, templates)
}

func (h *Handler) GetTemplateByID(c *gin.Context) {
	id := c.Param("id")
	for _, t := range templates {
		if t.ID == id {
			utils.SendSuccess(c, http.StatusOK, constants.MsgSuccess, t)
			return
		}
	}
	utils.SendError(c, http.StatusNotFound, constants.MsgNotFound)
}
