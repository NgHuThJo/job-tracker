import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../backend/openapi.yaml",
  output: "./src/shared/client",
  plugins: ["zod", "@tanstack/react-query"],
});
