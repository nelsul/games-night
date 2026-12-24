// Makes baked models small: equal corners shared, numbers as short as the eye allows, and packed for the browser's own
// decoder (EXT_meshopt_compression). node comprimir.mjs <folder with node_modules> <out> <in.glb> ...
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import { basename, join } from 'node:path';
import { statSync } from 'node:fs';

const [libs, out, ...files] = process.argv.slice(2);
const require = createRequire(join(libs, 'node_modules', 'x.js'));
const load = async (name) => import(pathToFileURL(require.resolve(name)).href);
const { NodeIO } = await load('@gltf-transform/core');
const { ALL_EXTENSIONS } = await load('@gltf-transform/extensions');
const { weld, dedup, meshopt } = await load('@gltf-transform/functions');
const { MeshoptEncoder, MeshoptDecoder } = await load('meshoptimizer');
await Promise.all([MeshoptEncoder.ready, MeshoptDecoder.ready]);
const io = new NodeIO().registerExtensions(ALL_EXTENSIONS).registerDependencies({ 'meshopt.encoder': MeshoptEncoder, 'meshopt.decoder': MeshoptDecoder });
for (const f of files) {
	const doc = await io.read(f);
	// A paint is told by its name alone: two that look the same to the packer aren't.
	await doc.transform(dedup({ keepUniqueNames: true }), weld(), meshopt({ encoder: MeshoptEncoder, level: 'medium', quantizePosition: 13, quantizeNormal: 8, quantizeTexcoord: 11, quantizeColor: 8, quantizeWeight: 8 }));
	const to = join(out, basename(f));
	await io.write(to, doc);
	console.log(basename(f), Math.round(statSync(f).size / 1024), '->', Math.round(statSync(to).size / 1024), 'KB');
}
