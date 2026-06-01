import process from "node:process";
import * as esbuild from "esbuild";

const buildOptions: esbuild.BuildOptions = {
    entryPoints: ["app.ts"],
    outfile: "../../static/js/app.js",
    platform: "browser",
    format: "esm",
    bundle: true,
    minify: true,
    sourcemap: false,
};

const watch = process.argv.includes("--watch");

if (watch) {
    const ctx = await esbuild.context(buildOptions);
    await ctx.watch();
    const cleanup = async () => {
        await ctx.dispose();
        process.exit();
    };
    process.on("SIGINT", cleanup);
    process.on("SIGTERM", cleanup);
} else {
    await esbuild.build(buildOptions);
}
