# Structural Engineering Assistant

An AI-powered web application for structural engineers that provides quick calculations, beam analysis, load calculations, and engineering problem-solving assistance using OpenAI and Go.

## Features

### 🔧 **Beam Analysis**
- Calculate bending moments, stresses, and deflections
- Support for different beam types (simply supported, cantilever, fixed)
- Material property integration
- Safety factor analysis
- Design recommendations

### 🏗️ **Load Calculation**
- Building load analysis (dead, live, snow, wind loads)
- Multi-story building support
- Location-based load factors
- Code compliance recommendations

### 🤖 **AI Calculator**
- Natural language engineering calculations
- Step-by-step explanations
- Calculation verification
- Support for various engineering problems

### 📊 **Materials Database**
- Common engineering materials (steel, concrete, wood)
- Material properties (density, Young's modulus, strength)
- Quick reference for design calculations

## Technology Stack

- **Backend**: Go with Gin framework
- **AI**: OpenAI GPT-4 for intelligent calculations
- **Frontend**: HTML, Tailwind CSS, JavaScript
- **API**: RESTful API design

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd structural-engineering-assistant
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env and add your OpenAI API key
   ```

4. **Run the application**
   ```bash
   go run .
   ```

5. **Open your browser**
   Navigate to `http://localhost:8080`

## Environment Variables

Create a `.env` file with the following variables:

```env
OPENAI_API_KEY=your_openai_api_key_here
PORT=8080
```

## API Endpoints

### Calculations
- `POST /api/calculate` - General engineering calculations
- `POST /api/verify` - Verify engineering calculations

### Analysis Tools
- `POST /api/beam-analysis` - Beam analysis calculations
- `POST /api/load-calculation` - Building load calculations

### Data
- `GET /api/materials` - Get engineering materials database

## Usage Examples

### Beam Analysis
```json
POST /api/beam-analysis
{
  "length": 5.0,
  "load": 10.0,
  "supportType": "simply_supported",
  "materialType": "steel",
  "beamType": "rectangular",
  "width": 200,
  "height": 400
}
```

### AI Calculation
```json
POST /api/calculate
{
  "type": "stress",
  "description": "Calculate stress in a steel column",
  "parameters": {
    "force": 100,
    "area": 50
  }
}
```

## Project Structure

```
structural-engineering-assistant/
├── main.go              # Main application entry point
├── handlers.go          # API handlers and business logic
├── go.mod              # Go module dependencies
├── .env.example        # Environment variables template
├── templates/
│   └── index.html      # Main HTML template
├── static/
│   └── app.js          # Frontend JavaScript
└── README.md           # This file
```

## Safety and Disclaimer

⚠️ **Important**: This tool is intended for educational and preliminary design purposes only. Always:

- Verify calculations with applicable building codes
- Consult with licensed structural engineers for final designs
- Cross-check results with established engineering software
- Follow local building regulations and standards

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Future Enhancements

- [ ] Additional beam types and loading conditions
- [ ] Seismic load calculations
- [ ] Connection design wizard
- [ ] Export calculations to PDF
- [ ] User accounts and calculation history
- [ ] Mobile responsive design improvements
- [ ] Integration with CAD software
- [ ] Advanced finite element analysis

## Support

For issues, questions, or suggestions, please open an issue on the GitHub repository.

---

**Built with ❤️ for structural engineers**
