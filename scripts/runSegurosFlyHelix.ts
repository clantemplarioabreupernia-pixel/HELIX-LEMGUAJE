import fs from 'node:fs';
import { INITIAL_COMPOUND_VOCABULARY } from '../src/data/vocabulary';
import { calculateEmissionRoyaltyP33, SEGUROSFLY_PLAN_CUBES } from '../src/data/segurosflyHelixDna';
import { formatRationalP33 } from '../src/utils/rationalP33';
import { compileHelixScript, runHelixProgram } from '../src/utils/helixVm';
import { solveHelixConstraints } from '../src/utils/helixSolver';
import { generateStructuredGoScriptFile } from '../src/utils/helixGoScriptExporter';

const insts = compileHelixScript(fs.readFileSync('./programs/segurosfly_tv.hlx', 'utf8'), INITIAL_COMPOUND_VOCABULARY);
const smt = solveHelixConstraints(insts);
const { finalState } = runHelixProgram(insts);
const roy = calculateEmissionRoyaltyP33(10n);

console.log('\n=== TRANSCRIPCIÓN COMPLETA DE SEGUROSFLY (05b6648) EN HELIX ===');
console.log(`Verificador SMT        : ${smt.status} (${smt.pccCertificate.certificateSha256.slice(0, 18)}...)`);
console.log(`Cubo 6F CID (IPFS)     : ${finalState.persistedRegisters['CUBE_6F_CID']}`);
console.log(`Firma Gödel del Cubo   : ${finalState.persistedRegisters['CUBE_6F_GODEL']}`);
console.log(`Puntos LiDAR en SoA    : ${finalState.persistedRegisters['LIDAR_POINTS']}`);
console.log(`Última TX Solidity     : ${finalState.persistedRegisters['LAST_SOLIDITY_TX']}`);
console.log(`Merkle Root Plan Max   : ${SEGUROSFLY_PLAN_CUBES[2].merkleRootSha256.slice(0, 24)}...`);
console.log(`Regalías 10 min (P33)  : Bruto=$${formatRationalP33(roy.grossUsd)} | Creador=$${formatRationalP33(roy.creatorUsd)}`);

const goCode = generateStructuredGoScriptFile(insts, smt.pccCertificate);
fs.writeFileSync('./programs/segurosfly_tv.go', goCode, 'utf8');
console.log(`Archivo Go Nativo      : ./programs/segurosfly_tv.go (${goCode.length} bytes)`);
