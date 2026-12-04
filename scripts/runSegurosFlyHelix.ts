import fs from 'node:fs';
import { INITIAL_COMPOUND_VOCABULARY } from '../src/data/vocabulary';
import { compileHelixScript, runHelixProgram } from '../src/utils/helixVm';
import { solveHelixConstraints } from '../src/utils/helixSolver';
import { generateStructuredGoScriptFile } from '../src/utils/helixGoScriptExporter';
import { createSegurosFlyBroadcastEngine, tickSegurosFlyBroadcastFrame, triggerSegurosFlyPlanRaycast } from '../src/utils/segurosflyHelixEngine';

const hlxSource = fs.readFileSync('./programs/segurosfly_tv.hlx', 'utf8');

console.log('\n=== 1. COMPILANDO SEGUROSFLY_TV.HLX ===');
const instructions = compileHelixScript(hlxSource, INITIAL_COMPOUND_VOCABULARY);
console.log(`Instrucciones compiladas : ${instructions.length}`);

console.log('\n=== 2. VERIFICACIÓN FORMAL SMT & CERTIFICADO PCC ===');
const smtReport = solveHelixConstraints(instructions);
console.log(`Estado Verificador SMT   : ${smtReport.status}`);
console.log(`Certificado PCC SHA256   : ${smtReport.pccCertificate.certificateSha256}`);
console.log(`Memoria Máxima Heap      : ${smtReport.maxHeapBytes} / ${smtReport.heapCapacityBytes} bytes`);
if (smtReport.findings.length > 0) {
  console.log('Hallazgos SMT            :', smtReport.findings);
}

console.log('\n=== 3. EJECUCIÓN EN MÁQUINA VIRTUAL HELIX (CUBO 6F + LIDAR + SOLIDITY) ===');
const { finalState } = runHelixProgram(instructions);
console.log(`Ciclos ejecutados        : ${finalState.stepCount}`);
console.log(`Cubo 6F CID (IPFS)       : ${finalState.persistedRegisters['CUBE_6F_CID']}`);
console.log(`Firma Gödel del Cubo     : ${finalState.persistedRegisters['CUBE_6F_GODEL']}`);
console.log(`Puntos LiDAR en SoA      : ${finalState.persistedRegisters['LIDAR_POINTS']}`);
console.log(`Última TX Solidity       : ${finalState.persistedRegisters['LAST_SOLIDITY_TX']}`);

console.log('\n=== 4. MOTOR DE EMISIÓN SEGUROSFLY-HELIX 60 FPS ===');
let tvEngine = createSegurosFlyBroadcastEngine(64);
tvEngine = tickSegurosFlyBroadcastFrame(tvEngine);
tvEngine = triggerSegurosFlyPlanRaycast(tvEngine, 'sf-plan-max');
console.log(`Canal Activo             : ${tvEngine.activeChannel.name}`);
console.log(`Trama QPSK-132 SHA256    : ${tvEngine.lastQpskBroadcastFrame.frameSha256.slice(0, 24)}...`);
console.log(`Conversión Raycast 3D    : ${tvEngine.lastCommercialConversion?.planTitle} (${tvEngine.lastCommercialConversion?.dailyRateP33})`);
console.log(`ABI Solidity Selector    : ${tvEngine.lastCommercialConversion?.abiSelector}`);

console.log('\n=== 5. EXPORTANDO CÓDIGO NATIVO A GO (programs/segurosfly_tv.go) ===');
const goCode = generateStructuredGoScriptFile(instructions, smtReport.pccCertificate);
fs.writeFileSync('./programs/segurosfly_tv.go', goCode, 'utf8');
console.log(`Archivo Go generado      : ./programs/segurosfly_tv.go (${goCode.length} bytes)`);
