import { spawn } from "node:child_process";
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { Type } from "typebox";

const CLI = process.env.SITEFACTORY_CLI ?? "sitefactory";
const RULES = process.env.SITEFACTORY_RULES_DIR ?? "backend/rules";
const DB = process.env.SITEFACTORY_DB_PATH ?? "data/sitefactory.db";

async function run(args: string[]): Promise<string> {
  return new Promise((resolve, reject) => {
    const child = spawn(CLI, ["--rules", RULES, "--db", DB, ...args], { stdio: ["ignore", "pipe", "pipe"] });
    let stdout = ""; let stderr = "";
    child.stdout.on("data", (chunk) => { stdout += chunk.toString(); });
    child.stderr.on("data", (chunk) => { stderr += chunk.toString(); });
    child.on("error", reject);
    child.on("close", (code) => code === 0 ? resolve(stdout) : reject(new Error(stderr || `CLI exited with ${code}`)));
  });
}

function tool(name: string, description: string, properties: Record<string, any>, required: string[], args: (input: any) => string[]) {
  return {
    name,
    label: name,
    description,
    parameters: Type.Object(properties),
    async execute(_toolCallId: string, input: any) {
      try { return { content: [{ type: "text", text: await run(args(input)) }], details: {} }; }
      catch (error) { return { content: [{ type: "text", text: `SiteFactory error: ${String(error)}` }], details: { error: true } }; }
    },
  };
}

export default function siteFactoryExtension(pi: ExtensionAPI) {
  pi.registerTool(tool("sf_score_product", "Run deterministic Product Score using evidence values.", {
    search_volume: Type.Optional(Type.Number()), trend_direction: Type.Optional(Type.String()), cpc: Type.Optional(Type.Number()),
    affiliate_commission_pct: Type.Optional(Type.Number()), product_price: Type.Optional(Type.Number()), keyword_difficulty: Type.Optional(Type.Number()),
    serp_big_brands: Type.Optional(Type.Number()), supply_availability: Type.Optional(Type.Number()), mvp_effort_days: Type.Optional(Type.Number()),
    content_pages_estimate: Type.Optional(Type.Number()), market_countries: Type.Optional(Type.Number()), payback_months: Type.Optional(Type.Number()),
  }, [], (input) => ["score", "product", "--json", JSON.stringify(input)]));

  pi.registerTool(tool("sf_score_domain", "Run deterministic Domain Score.", {
    semantic_fit: Type.Optional(Type.Number()), brand_score: Type.Optional(Type.Number()), spell_score: Type.Optional(Type.Number()),
    seo_topic_fit: Type.Optional(Type.Number()), extensibility_score: Type.Optional(Type.Number()), tld_score: Type.Optional(Type.Number()), history_clean: Type.Optional(Type.Number()),
  }, [], (input) => ["score", "domain", "--json", JSON.stringify(input)]));

  pi.registerTool(tool("sf_score_site", "Run deterministic Site Score.", {
    validation_score: Type.Optional(Type.Number()), keyword_coverage: Type.Optional(Type.Number()), intent_clarity: Type.Optional(Type.Number()),
    launch_page_count: Type.Optional(Type.Number()), monetization_score: Type.Optional(Type.Number()), differentiation_score: Type.Optional(Type.Number()),
    tech_score: Type.Optional(Type.Number()), operational_score: Type.Optional(Type.Number()),
  }, [], (input) => ["score", "site", "--json", JSON.stringify(input)]));

  pi.registerTool(tool("sf_gates", "Evaluate SiteFactory BLOCK/WARN gates.", {
    has_product: Type.Boolean(), business_model: Type.String(), domain_ownership: Type.String(), domain_registered: Type.Boolean(),
    trademark_risk: Type.Boolean(), history_status: Type.String(), spell_score: Type.Optional(Type.Number()), expected_market: Type.String(), project_market: Type.String(), has_verified_kw: Type.Boolean(),
  }, ["has_product", "business_model", "domain_ownership", "domain_registered", "trademark_risk", "history_status", "expected_market", "project_market", "has_verified_kw"], (input) => ["gates", "--json", JSON.stringify(input)]));

  pi.registerTool(tool("sf_final_score", "Calculate Product*0.4 + Domain*0.25 + Site*0.35.", {
    product_score: Type.Number(), domain_score: Type.Number(), site_score: Type.Number(),
  }, ["product_score", "domain_score", "site_score"], (input) => ["final", String(input.product_score), String(input.domain_score), String(input.site_score)]));

  pi.registerTool(tool("sf_eval", "Run the full project evaluation: deterministic scores, hard gates and GO/CONDITIONAL/NO_GO decision from stored evidence.", {
    project_id: Type.Number(), product_id: Type.Number(), domain_id: Type.Number(),
  }, ["project_id", "product_id", "domain_id"], (input) => ["eval", "--project", String(input.project_id), "--product", String(input.product_id), "--domain", String(input.domain_id)]));

  pi.registerTool(tool("sf_keywords", "Store or inspect a product's VERIFIED keyword set (keywords_verified gate evidence). Omit keywords_json to inspect.", {
    product_id: Type.Number(), keywords_json: Type.Optional(Type.String()),
  }, ["product_id"], (input) => {
    const args = ["keywords", "--product", String(input.product_id)];
    if (input.keywords_json) args.push("--set", input.keywords_json);
    return args;
  }));

  pi.registerTool(tool("sf_provider_status", "Show configured provider availability; no credentials are exposed.", {}, [], () => ["provider-status"]));

  pi.registerTool(tool("sf_plan_site", "Generate a deterministic website plan and build-task DAG for an approved product/domain pair.", {
    project_id: Type.Number(), product_id: Type.Number(), domain_id: Type.Number(), out: Type.Optional(Type.String()), stack: Type.Optional(Type.String()),
  }, ["project_id", "product_id", "domain_id"], (input) => {
    const args = ["plan", "--project", String(input.project_id), "--product", String(input.product_id), "--domain", String(input.domain_id)];
    if (input.out) args.push("--out", String(input.out));
    if (input.stack) args.push("--stack", String(input.stack));
    return args;
  }));

  pi.registerTool(tool("sf_create_build_tasks", "Create the project build-task DAG from an existing website plan.", {
    project_id: Type.Number(), plan: Type.String(), out: Type.Optional(Type.String()),
  }, ["project_id", "plan"], (input) => {
    const args = ["tasks", "--project", String(input.project_id), "--plan", String(input.plan)];
    if (input.out) args.push("--out", String(input.out));
    return args;
  }));
}
