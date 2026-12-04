import fs from 'node:fs';
import { INITIAL_COMPOUND_VOCABULARY } from '../src/data/vocabulary';
import { calculateEmissionRoyaltyP33 } from '../src/data/segurosflyHelixDna';
import { formatRationalP33 } from '../src/utils/rationalP33';
import { compileHelixScript, runHelixProgram } from '../src/utils/helixVm';
import { solveHelixConstraints } from '../src/utils/helixSolver';
import { generateStructuredGoScriptFile } from '../src/utils/helixGoScriptExporter';
import { createSegurosFlyBroadcastEngine, tickSegurosFlyBroadcastFrame, triggerSegurosFlyPlanRaycast } from '../src/utils/segurosflyHelixEngine';

const hlxSource = fs.readFileSync('./programs/segurosfly_tv.hlx', 'utf8');
const instructions = compileHelixScript(hlxSource, INITIAL_COMPOUND_VOCABULARY);
const smtReport = solveHelixConstraints(instructions);
const { finalState } = runHelixProgram(instructions);

let tvEngine = createSegurosFlyBroadcastEngine(64);
tvEngine = tickSegurosFlyBroadcastFrame(tvEngine);
tvEngine = triggerSegurosFlyPlanRaycast(tvEngine, 'sf-plan-max');

const royalty10Min = calculateEmissionRoyaltyP33(10n);

console.log('\n=== SEGUROSFLY TV — TRANSCRIPCIÓN TOTAL A HELIX v2.0 ===');
console.log(`Verificador SMT        : ${smtReport.status} (Certificado ${smtReport.pccCertificate.certificateSha256.slice(0, 20)}...)`);
console.log(`Canal Activo           : ${tvEngine.activeChannel.name}`);
console.log(`Merkle Root del Canal  : ${tvEngine.activeChannel.merkleRootSha256.slice(0, 24)}...`);
console.log(`Merkle Root Plan Max   : ${tvEngine.activePlan.merkleRootSha256.slice(0, 24)}...`);
console.log(`Regalías 10 min (P33)  : Bruto=$${formatRationalP33(royalty10Min.grossUsd)} | Creador=$${formatRationalP33(royalty10Min.creatorUsd)} | Sponsor=$${formatRationalP33(royalty10Min.sponsorUsd)} | Estación=$${formatRationalP33(royalty10Min.stationUsd)}`);
console.log(`Conversión Raycast 3D  : ${tvEngine.lastCommercialConversion?.planTitle} -> ABI ${tvEngine.lastCommercialConversion?.abiSelector}`);
console.log(`Ciclos VM Ejecutados   : ${finalState.stepCount}`);

const goCode = generateStructuredGoScriptFile(instructions, smtReport.pccCertificate);
fs.writeFileSync('./programs/segurosfly_tv.go', goCode, 'utf8');
console.log(`Exportado a Go Nativo  : ./programs/segurosfly_tv.go (${goCode.length} bytes)`);
