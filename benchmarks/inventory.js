import grpc from "k6/net/grpc";
import execution from "k6/execution";
import { dataset } from "./dataset.js";
import { check } from "k6";
import { Rate } from "k6/metrics";

const client = new grpc.Client();
client.load(["/scripts"], "inventory.proto");

let connected = false;
const errors = new Rate("inventory_errors");

export const options = {
  summaryTrendStats: ["avg", "min", "med", "max", "p(90)", "p(95)", "p(99)"],
  scenarios: {
    inventory: {
      executor: "constant-arrival-rate",
      rate: Number(__ENV.RATE || 100),
      timeUnit: "1s",
      duration: __ENV.DURATION || "2m",
      preAllocatedVUs: 200,
      maxVUs: 200,
    },
  },
  thresholds: {
    inventory_errors: ["rate<0.01"],
    checks: ["rate==1"],
    grpc_req_duration: ["p(95)<100"],
    dropped_iterations: ["count==0"],
  },
};

export default function () {
  if (!connected) {
    client.connect("inventory.marketplace.svc.cluster.local:9097", { plaintext: true });
    connected = true;
  }
  const product = dataset.products[execution.scenario.iterationInTest % dataset.products.length];
  const response = client.invoke("inventory.v1.InventoryService/GetStock", {
    product_id: product.id,
  });
  const valid = check(response, {
    "gRPC OK": (r) => r.status === grpc.StatusOK,
    "correct stock returned": (r) =>
      r.message &&
      r.message.stock &&
      r.message.stock.productId === product.id &&
      r.message.stock.availableQty === 100,
  });
  errors.add(!valid);
}

export function handleSummary(data) {
  return { stdout: `BENCHMARK_SUMMARY=${JSON.stringify(data)}\n` };
}
