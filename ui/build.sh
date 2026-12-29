set -e
node_modules/.bin/esbuild panel.jsx extras.jsx --bundle --minify --target=chrome87 --outdir=dist --legal-comments=external
node combine.cjs
