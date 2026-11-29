# Builder: compile TypeScript to JavaScript.
FROM node:22-bookworm-slim AS builder

WORKDIR /app

# npm ci runs the postinstall script that patches prismarine-viewer, so the
# script must be in place first.
COPY package.json package-lock.json ./
COPY scripts/ scripts/
RUN npm ci

COPY tsconfig.json tsconfig.base.json tsconfig.app.json tsconfig.gen.json ./
COPY src/ src/

RUN npm run build

# Runtime: Playwright image ships Chromium + system deps. Needed for the
# prismarine-viewer → headless Chromium screenshot pipeline.
FROM mcr.microsoft.com/playwright:v1.49.0-jammy

WORKDIR /app

# The viewer patch needs devDependencies (minecraft-assets, webpack), which
# this stage omits. The builder stage has already patched prismarine-viewer,
# so skip the patch here and copy the patched package over below.
COPY package.json package-lock.json ./
COPY scripts/ scripts/
RUN SKIP_VIEWER_PATCH=1 npm ci --omit=dev

# Playwright's base image has Chromium, but installing via the Playwright CLI
# ensures the browser download matches the playwright npm package version.
RUN npx playwright install chromium

COPY --from=builder /app/dist/ dist/
COPY --from=builder /app/node_modules/prismarine-viewer/ node_modules/prismarine-viewer/

# Playwright's image already ships a non-root `pwuser`. Run as that user.
USER pwuser
EXPOSE 50051
ENTRYPOINT ["node", "dist/index.js"]
