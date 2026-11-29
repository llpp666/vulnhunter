import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "VulnHunter",
  version: packageJson.version,
  copyright: `© ${currentYear}, VulnHunter — a derivative work of ARTEX (AGPL-3.0).`,
  meta: {
    title: "VulnHunter — 自主渗透测试控制台",
    description: "LLM 驱动的自主渗透测试系统控制台",
  },
};
