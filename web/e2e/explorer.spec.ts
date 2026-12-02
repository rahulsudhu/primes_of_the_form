import { expect, test } from "@playwright/test";

const cases = [
  { n: 5, heading: "Exact congruence classification", graph: "well" },
  { n: 14, heading: "Necessary congruence conditions", graph: "well" },
  { n: -5, heading: "Exact congruence classification", graph: "river" },
  { n: -4, heading: "Congruence classification not applicable", graph: "lake" },
];

for (const item of cases) {
  test(`${item.graph} result for n=${item.n}`, async ({ page }, testInfo) => {
    await page.goto(`/?n=${item.n}`);
    await expect(page.getByRole("heading", { name: item.heading })).toBeVisible();
    await expect(page.getByTestId("graph-stage")).toBeVisible();
    await expect(page.locator(".graph-stage canvas").first()).toBeVisible();
    await testInfo.attach(`${item.n}-${testInfo.project.name}-result`, {
      body: await page.locator(".result-banner").screenshot({ animations: "disabled" }),
      contentType: "image/png",
    });
  });
}

test("graph controls remain interactive", async ({ page }) => {
  await page.goto("/?n=-5");
  await expect(page.getByTestId("graph-stage")).toBeVisible();
  await page.getByRole("button", { name: "Hide labels" }).click();
  await expect(page.getByRole("button", { name: "Show labels" })).toBeVisible();
  await page.getByRole("button", { name: "Fit graph" }).click();
});
