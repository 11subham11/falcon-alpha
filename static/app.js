// Tab navigation
function showTab(tabName) {
    // Hide all tabs
    document.querySelectorAll('.tab-content').forEach(tab => {
        tab.classList.add('hidden');
    });
    
    // Remove active state from all tab buttons
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.remove('text-blue-600', 'border-b-2', 'border-blue-600');
        btn.classList.add('text-gray-600');
    });
    
    // Show selected tab
    document.getElementById(tabName + '-tab').classList.remove('hidden');
    
    // Add active state to selected tab button
    const activeBtn = document.querySelector(`[data-tab="${tabName}"]`);
    activeBtn.classList.remove('text-gray-600');
    activeBtn.classList.add('text-blue-600', 'border-b-2', 'border-blue-600');
}

// Beam Analysis
document.getElementById('beamForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const data = {
        length: parseFloat(document.getElementById('beamLength').value),
        load: parseFloat(document.getElementById('beamLoad').value),
        supportType: document.getElementById('supportType').value,
        materialType: document.getElementById('materialType').value,
        beamType: document.getElementById('beamType').value,
        width: parseFloat(document.getElementById('beamWidth').value),
        height: parseFloat(document.getElementById('beamHeight').value)
    };
    
    try {
        const response = await fetch('/api/beam-analysis', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        displayBeamResults(result);
    } catch (error) {
        console.error('Error:', error);
        showError('beamResults', 'Failed to analyze beam. Please try again.');
    }
});

function displayBeamResults(result) {
    const resultsDiv = document.getElementById('beamResults');
    
    const safetyClass = result.isSafe ? 'text-green-600' : 'text-red-600';
    const safetyIcon = result.isSafe ? 'fa-check-circle' : 'fa-exclamation-triangle';
    const safetyText = result.isSafe ? 'SAFE' : 'UNSAFE';
    
    resultsDiv.innerHTML = `
        <div class="space-y-4">
            <div class="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                <span class="font-medium">Safety Status:</span>
                <span class="${safetyClass} font-bold">
                    <i class="fas ${safetyIcon} mr-1"></i>${safetyText}
                </span>
            </div>
            
            <div class="grid grid-cols-2 gap-4">
                <div class="p-3 bg-blue-50 rounded-lg">
                    <div class="text-sm text-gray-600">Max Moment</div>
                    <div class="text-lg font-semibold text-blue-600">${result.maxMoment.toFixed(2)} kN·m</div>
                </div>
                <div class="p-3 bg-green-50 rounded-lg">
                    <div class="text-sm text-gray-600">Max Stress</div>
                    <div class="text-lg font-semibold text-green-600">${result.maxStress.toFixed(2)} MPa</div>
                </div>
                <div class="p-3 bg-yellow-50 rounded-lg">
                    <div class="text-sm text-gray-600">Deflection</div>
                    <div class="text-lg font-semibold text-yellow-600">${result.deflection.toFixed(2)} mm</div>
                </div>
                <div class="p-3 bg-purple-50 rounded-lg">
                    <div class="text-sm text-gray-600">Stress Ratio</div>
                    <div class="text-lg font-semibold text-purple-600">${(result.stressRatio * 100).toFixed(1)}%</div>
                </div>
            </div>
            
            <div class="p-3 bg-gray-50 rounded-lg">
                <div class="text-sm text-gray-600 mb-2">Material: ${result.material.name}</div>
                <div class="text-xs text-gray-500">
                    Yield Strength: ${result.material.yieldStrength} MPa | 
                    Young's Modulus: ${result.material.youngsModulus} GPa
                </div>
            </div>
            
            ${result.recommendations.length > 0 ? `
            <div class="p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
                <div class="font-medium text-yellow-800 mb-2">
                    <i class="fas fa-lightbulb mr-1"></i>Recommendations:
                </div>
                <ul class="text-sm text-yellow-700 space-y-1">
                    ${result.recommendations.map(rec => `<li>• ${rec}</li>`).join('')}
                </ul>
            </div>
            ` : ''}
        </div>
    `;
}

// Load Calculation
document.getElementById('loadForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const data = {
        buildingType: document.getElementById('buildingType').value,
        area: parseFloat(document.getElementById('buildingArea').value),
        floors: parseInt(document.getElementById('buildingFloors').value),
        location: document.getElementById('buildingLocation').value,
        roofType: document.getElementById('roofType').value,
        occupancyType: document.getElementById('occupancyType').value
    };
    
    try {
        const response = await fetch('/api/load-calculation', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        displayLoadResults(result);
    } catch (error) {
        console.error('Error:', error);
        showError('loadResults', 'Failed to calculate loads. Please try again.');
    }
});

function displayLoadResults(result) {
    const resultsDiv = document.getElementById('loadResults');
    
    resultsDiv.innerHTML = `
        <div class="space-y-4">
            <div class="grid grid-cols-2 gap-4">
                <div class="p-3 bg-blue-50 rounded-lg">
                    <div class="text-sm text-gray-600">Dead Load</div>
                    <div class="text-lg font-semibold text-blue-600">${result.deadLoad.toFixed(2)} kN</div>
                </div>
                <div class="p-3 bg-green-50 rounded-lg">
                    <div class="text-sm text-gray-600">Live Load</div>
                    <div class="text-lg font-semibold text-green-600">${result.liveLoad.toFixed(2)} kN</div>
                </div>
                <div class="p-3 bg-cyan-50 rounded-lg">
                    <div class="text-sm text-gray-600">Snow Load</div>
                    <div class="text-lg font-semibold text-cyan-600">${result.snowLoad.toFixed(2)} kN</div>
                </div>
                <div class="p-3 bg-indigo-50 rounded-lg">
                    <div class="text-sm text-gray-600">Wind Load</div>
                    <div class="text-lg font-semibold text-indigo-600">${result.windLoad.toFixed(2)} kN</div>
                </div>
            </div>
            
            <div class="p-4 bg-red-50 border border-red-200 rounded-lg">
                <div class="text-sm text-gray-600 mb-1">Total Load</div>
                <div class="text-2xl font-bold text-red-600">${result.totalLoad.toFixed(2)} kN</div>
                <div class="text-sm text-gray-500 mt-1">Load per floor: ${result.loadPerFloor.toFixed(2)} kN</div>
            </div>
            
            ${result.recommendations.length > 0 ? `
            <div class="p-3 bg-yellow-50 border border-yellow-200 rounded-lg">
                <div class="font-medium text-yellow-800 mb-2">
                    <i class="fas fa-lightbulb mr-1"></i>Recommendations:
                </div>
                <ul class="text-sm text-yellow-700 space-y-1">
                    ${result.recommendations.map(rec => `<li>• ${rec}</li>`).join('')}
                </ul>
            </div>
            ` : ''}
        </div>
    `;
}

// AI Calculator
document.getElementById('calculatorForm').addEventListener('submit', async function(e) {
    e.preventDefault();
    
    const description = document.getElementById('calculationDescription').value;
    const parametersText = document.getElementById('calculationParameters').value;
    
    let parameters = {};
    if (parametersText) {
        try {
            parameters = JSON.parse(parametersText);
        } catch (error) {
            showError('calculatorResults', 'Invalid JSON format for parameters');
            return;
        }
    }
    
    const data = {
        type: document.getElementById('calculationType').value,
        description: description,
        parameters: parameters
    };
    
    try {
        const response = await fetch('/api/calculate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        displayCalculatorResults(result);
    } catch (error) {
        console.error('Error:', error);
        showError('calculatorResults', 'Failed to perform calculation. Please try again.');
    }
});

async function verifyCalculation() {
    const description = document.getElementById('calculationDescription').value;
    const parametersText = document.getElementById('calculationParameters').value;
    
    let parameters = {};
    if (parametersText) {
        try {
            parameters = JSON.parse(parametersText);
        } catch (error) {
            showError('calculatorResults', 'Invalid JSON format for parameters');
            return;
        }
    }
    
    const data = {
        type: document.getElementById('calculationType').value,
        description: description,
        parameters: parameters
    };
    
    try {
        const response = await fetch('/api/verify', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        displayVerificationResults(result);
    } catch (error) {
        console.error('Error:', error);
        showError('calculatorResults', 'Failed to verify calculation. Please try again.');
    }
}

function displayCalculatorResults(result) {
    const resultsDiv = document.getElementById('calculatorResults');
    
    resultsDiv.innerHTML = `
        <div class="p-4 bg-green-50 border border-green-200 rounded-lg">
            <div class="font-medium text-green-800 mb-2">
                <i class="fas fa-calculator mr-1"></i>Calculation Results
            </div>
            <div class="text-sm text-gray-700 mb-2">
                <strong>Result:</strong> ${JSON.stringify(result.result)}
            </div>
            <div class="text-sm text-gray-700 mb-2">
                <strong>Explanation:</strong> ${result.explanation}
            </div>
            <div class="text-sm text-gray-700 mb-2">
                <strong>Verification:</strong> ${result.verification}
            </div>
            <div class="text-sm text-gray-700">
                <strong>Confidence:</strong> ${(result.confidence * 100).toFixed(1)}%
            </div>
        </div>
    `;
}

function displayVerificationResults(result) {
    const resultsDiv = document.getElementById('calculatorResults');
    
    resultsDiv.innerHTML = `
        <div class="p-4 bg-blue-50 border border-blue-200 rounded-lg">
            <div class="font-medium text-blue-800 mb-2">
                <i class="fas fa-check-circle mr-1"></i>Verification Results
            </div>
            <div class="text-sm text-gray-700">
                <strong>Status:</strong> <span class="text-green-600">${result.status}</span>
            </div>
            <div class="text-sm text-gray-700 mt-2 whitespace-pre-line">
                ${result.verification}
            </div>
        </div>
    `;
}

// Materials
async function loadMaterials() {
    try {
        const response = await fetch('/api/materials');
        const result = await response.json();
        displayMaterials(result.materials);
    } catch (error) {
        console.error('Error:', error);
        document.getElementById('materialsList').innerHTML = 
            '<div class="col-span-full text-center text-red-600">Failed to load materials</div>';
    }
}

function displayMaterials(materials) {
    const materialsDiv = document.getElementById('materialsList');
    
    materialsDiv.innerHTML = materials.map(material => `
        <div class="p-4 bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow">
            <div class="font-semibold text-gray-800 mb-2">${material.name}</div>
            <div class="text-sm text-gray-600 space-y-1">
                <div><strong>Type:</strong> ${material.type}</div>
                <div><strong>Density:</strong> ${material.density} kg/m³</div>
                <div><strong>Young's Modulus:</strong> ${material.youngsModulus} GPa</div>
                <div><strong>Yield Strength:</strong> ${material.yieldStrength} MPa</div>
                <div><strong>Ultimate Strength:</strong> ${material.ultimateStrength} MPa</div>
                <div><strong>Poisson's Ratio:</strong> ${material.poissonsRatio}</div>
            </div>
        </div>
    `).join('');
}

// Utility functions
function showError(containerId, message) {
    const container = document.getElementById(containerId);
    container.innerHTML = `
        <div class="p-4 bg-red-50 border border-red-200 rounded-lg">
            <div class="text-red-600">
                <i class="fas fa-exclamation-circle mr-1"></i>${message}
            </div>
        </div>
    `;
}

// Initialize on page load
document.addEventListener('DOMContentLoaded', function() {
    // Set default tab
    showTab('beam');
});
