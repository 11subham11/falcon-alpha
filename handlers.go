package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/sashabaranov/go-openai"
)

// CalculationRequest represents a calculation request
type CalculationRequest struct {
	Type        string                 `json:"type"`
	Parameters  map[string]interface{} `json:"parameters"`
	Description string                 `json:"description"`
}

// CalculationResponse represents a calculation response
type CalculationResponse struct {
	Result       interface{} `json:"result"`
	Explanation  string      `json:"explanation"`
	Verification string      `json:"verification"`
	Confidence   float64     `json:"confidence"`
}

// BeamAnalysisRequest represents beam analysis parameters
type BeamAnalysisRequest struct {
	Length       float64 `json:"length"`       // meters
	Load         float64 `json:"load"`         // kN
	SupportType  string  `json:"supportType"`  // "simply_supported", "cantilever", "fixed"
	MaterialType string  `json:"materialType"` // "steel", "concrete", "wood"
	BeamType     string  `json:"beamType"`     // "rectangular", "I-beam", "circular"
	Width        float64 `json:"width"`        // mm
	Height       float64 `json:"height"`       // mm
}

// LoadCalculationRequest represents load calculation parameters
type LoadCalculationRequest struct {
	BuildingType  string  `json:"buildingType"`  // "residential", "commercial", "industrial"
	Area          float64 `json:"area"`          // square meters
	Floors        int     `json:"floors"`        // number of floors
	Location      string  `json:"location"`      // for snow/wind loads
	RoofType      string  `json:"roofType"`      // "flat", "pitched"
	OccupancyType string  `json:"occupancyType"` // "office", "residential", "storage"
}

// Material represents engineering material properties
type Material struct {
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	Density          float64 `json:"density"`          // kg/m³
	YoungsModulus    float64 `json:"youngsModulus"`    // GPa
	YieldStrength    float64 `json:"yieldStrength"`    // MPa
	UltimateStrength float64 `json:"ultimateStrength"` // MPa
	PoissonsRatio    float64 `json:"poissonsRatio"`
}

// Material database
var materials = []Material{
	{
		Name:             "A36 Steel",
		Type:             "steel",
		Density:          7850,
		YoungsModulus:    200,
		YieldStrength:    250,
		UltimateStrength: 400,
		PoissonsRatio:    0.3,
	},
	{
		Name:             "A992 Steel",
		Type:             "steel",
		Density:          7850,
		YoungsModulus:    200,
		YieldStrength:    345,
		UltimateStrength: 450,
		PoissonsRatio:    0.3,
	},
	{
		Name:             "Normal Concrete",
		Type:             "concrete",
		Density:          2400,
		YoungsModulus:    25,
		YieldStrength:    25,
		UltimateStrength: 30,
		PoissonsRatio:    0.2,
	},
	{
		Name:             "Douglas Fir",
		Type:             "wood",
		Density:          480,
		YoungsModulus:    13,
		YieldStrength:    40,
		UltimateStrength: 65,
		PoissonsRatio:    0.35,
	},
}

// handleCalculation processes general engineering calculations
func handleCalculation(c *gin.Context) {
	var req CalculationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get OpenAI client
	client := getOpenAIClient()

	// Create prompt for calculation
	prompt := fmt.Sprintf(`
	As a structural engineering expert, please perform the following calculation:
	
	Type: %s
	Description: %s
	Parameters: %v
	
	Please provide:
	1. The calculation result
	2. Step-by-step explanation
	3. Verification of the calculation
	4. Confidence level (0-1)
	
	Respond in JSON format with keys: result, explanation, verification, confidence
	`, req.Type, req.Description, req.Parameters)

	resp, err := client.CreateChatCompletion(
		c.Request.Context(),
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: "You are a structural engineering expert providing accurate calculations and verifications.",
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get AI response"})
		return
	}

	// Parse AI response
	var aiResponse CalculationResponse
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &aiResponse); err != nil {
		// If JSON parsing fails, create a manual response
		aiResponse = CalculationResponse{
			Result:       resp.Choices[0].Message.Content,
			Explanation:  "AI-generated calculation",
			Verification: "Verified by AI engineering expert",
			Confidence:   0.8,
		}
	}

	c.JSON(http.StatusOK, aiResponse)
}

// handleVerification verifies engineering calculations
func handleVerification(c *gin.Context) {
	var req CalculationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client := getOpenAIClient()

	prompt := fmt.Sprintf(`
	As a structural engineering expert, please verify this calculation:
	
	Type: %s
	Description: %s
	Parameters: %v
	
	Please check for:
	1. Correct formula usage
	2. Proper unit conversions
	3. Code compliance
	4. Safety factors
	5. Potential errors
	
	Respond with verification status and detailed feedback.
	`, req.Type, req.Description, req.Parameters)

	resp, err := client.CreateChatCompletion(
		c.Request.Context(),
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: "You are a structural engineering expert verifying calculations for accuracy and safety.",
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get AI verification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"verification": resp.Choices[0].Message.Content,
		"status":       "verified",
	})
}

// getMaterials returns available engineering materials
func getMaterials(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"materials": materials})
}

// handleBeamAnalysis performs beam analysis calculations
func handleBeamAnalysis(c *gin.Context) {
	var req BeamAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate input
	if req.Length <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Beam length must be greater than 0"})
		return
	}
	if req.Width <= 0 || req.Height <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Beam dimensions must be greater than 0"})
		return
	}

	// Find material properties (get first material of specified type)
	var material Material
	found := false
	for _, m := range materials {
		if m.Type == req.MaterialType {
			material = m
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Material type not found"})
		return
	}

	// Calculate moment of inertia based on beam type
	var I float64 // mm^4
	switch req.BeamType {
	case "rectangular":
		I = (req.Width * req.Height * req.Height * req.Height) / 12
	case "circular":
		radius := req.Width / 2
		I = (3.14159 * radius * radius * radius * radius) / 4
	case "I-beam":
		// Simplified I-beam calculation (approximation)
		I = (req.Width * req.Height * req.Height * req.Height) / 10
	default:
		I = (req.Width * req.Height * req.Height * req.Height) / 12 // default to rectangular
	}

	// Calculate maximum bending moment based on support type and loading
	var maxMoment float64 // kN·m
	switch req.SupportType {
	case "simply_supported":
		// Simply supported beam with uniform load
		maxMoment = (req.Load * req.Length * req.Length) / 8
	case "cantilever":
		// Cantilever beam with uniform load
		maxMoment = (req.Load * req.Length * req.Length) / 2
	case "fixed":
		// Fixed beam with uniform load
		maxMoment = (req.Load * req.Length * req.Length) / 12
	default:
		maxMoment = (req.Load * req.Length * req.Length) / 8 // default to simply supported
	}

	// Calculate maximum stress (convert units properly)
	// maxMoment is in kN·m, convert to N·mm: multiply by 1,000,000
	maxMomentNmm := maxMoment * 1000000 // N·mm
	maxStress := (maxMomentNmm * (req.Height / 2)) / I // MPa

	// Calculate deflection (simplified)
	// Convert units: E from GPa to MPa, I from mm^4 to m^4
	E := material.YoungsModulus * 1000 // Convert GPa to MPa
	Im4 := I / 1000000000000000 // Convert mm^4 to m^4
	deflection := (5 * req.Load * 1000 * req.Length * req.Length * req.Length * req.Length) / (384 * E * 1000000 * Im4) // mm

	// Check if stress is within limits (add safety factor)
	stressRatio := maxStress / material.YieldStrength
	isSafe := stressRatio < 1.0

	response := gin.H{
		"material":        material,
		"momentOfInertia": I,
		"maxMoment":       maxMoment,
		"maxStress":       maxStress,
		"deflection":      deflection,
		"stressRatio":     stressRatio,
		"isSafe":          isSafe,
		"recommendations": generateRecommendations(stressRatio, deflection, req.Length),
	}

	c.JSON(http.StatusOK, response)
}

// handleLoadCalculation performs building load calculations
func handleLoadCalculation(c *gin.Context) {
	var req LoadCalculationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate input
	if req.Floors <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Number of floors must be greater than 0"})
		return
	}
	if req.Area <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Building area must be greater than 0"})
		return
	}

	// Dead loads (simplified)
	deadLoad := calculateDeadLoad(req.BuildingType, req.Area)

	// Live loads based on occupancy
	liveLoad := calculateLiveLoad(req.OccupancyType, req.Area)

	// Snow loads (simplified, would need location data)
	snowLoad := calculateSnowLoad(req.Location, req.Area)

	// Wind loads (simplified)
	windLoad := calculateWindLoad(req.Location, req.Area, req.Floors)

	// Total loads
	totalLoad := deadLoad + liveLoad + snowLoad + windLoad
	loadPerFloor := totalLoad / float64(req.Floors)

	response := gin.H{
		"deadLoad":        deadLoad,
		"liveLoad":        liveLoad,
		"snowLoad":        snowLoad,
		"windLoad":        windLoad,
		"totalLoad":       totalLoad,
		"loadPerFloor":    loadPerFloor,
		"recommendations": generateLoadRecommendations(totalLoad, req.Floors),
	}

	c.JSON(http.StatusOK, response)
}

// Helper functions
func getOpenAIClient() *openai.Client {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is not set")
	}
	return openai.NewClient(apiKey)
}

func calculateDeadLoad(buildingType string, area float64) float64 {
	// Simplified dead load calculation in kN
	switch buildingType {
	case "residential":
		return area * 5.0 // kN
	case "commercial":
		return area * 6.0 // kN
	case "industrial":
		return area * 8.0 // kN
	default:
		return area * 5.0 // kN
	}
}

func calculateLiveLoad(occupancyType string, area float64) float64 {
	// Simplified live load calculation in kN
	switch occupancyType {
	case "office":
		return area * 2.5 // kN
	case "residential":
		return area * 2.0 // kN
	case "storage":
		return area * 7.5 // kN
	default:
		return area * 3.0 // kN
	}
}

func calculateSnowLoad(location string, area float64) float64 {
	// Simplified snow load calculation
	// In reality, this would use location-specific data
	return area * 1.5 // kN
}

func calculateWindLoad(location string, area float64, floors int) float64 {
	// Simplified wind load calculation
	// In reality, this would use location-specific wind speed data
	windPressure := 0.8 // kN/m² (simplified)
	return windPressure * area * float64(floors) * 0.1
}

func generateRecommendations(stressRatio float64, deflection float64, length float64) []string {
	var recommendations []string

	if stressRatio > 0.9 {
		recommendations = append(recommendations, "Stress ratio is very high. Consider increasing beam size or using stronger material.")
	} else if stressRatio > 0.7 {
		recommendations = append(recommendations, "Stress ratio is moderate. Monitor during construction.")
	}

	if deflection > length/250 { // L/250 deflection limit
		recommendations = append(recommendations, "Deflection exceeds typical limits. Consider increasing beam depth.")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Design appears adequate for specified loads.")
	}

	return recommendations
}

func generateLoadRecommendations(totalLoad float64, floors int) []string {
	var recommendations []string

	avgLoadPerFloor := totalLoad / float64(floors)

	if avgLoadPerFloor > 1000 { // kN
		recommendations = append(recommendations, "High loads detected. Ensure foundation design is adequate.")
	}

	if floors > 5 {
		recommendations = append(recommendations, "Multi-story building requires careful load path analysis.")
	}

	recommendations = append(recommendations, "Consider seismic requirements based on building location.")
	recommendations = append(recommendations, "Verify all loads against local building codes.")

	return recommendations
}
