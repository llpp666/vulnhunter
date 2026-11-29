"use client";

import * as React from "react";

import { GaugeIcon, RefreshCwIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { api } from "@/lib/api";
import type { NoiseProfileName, NoiseStatus } from "@/lib/types";

// Mirrors egress.Profiles in egress/egress.go; the jitter of one send is
// min(Jitter/RPS, 250 ms).
const profiles: { value: NoiseProfileName; label: string; limits: string }[] = [
  { value: "off", label: "关闭", limits: "关闭：请求及其时序不做调整，也不做任何计数。" },
  {
    value: "quiet",
    label: "安静",
    limits:
      "每主机 2 req/s（突发 4），每主机并发 1、全局 8，抖动最多 250 ms，同一任务的相同 GET 缓存 60 s，429/503 最多重试 3 次。",
  },
  {
    value: "balanced",
    label: "均衡",
    limits:
      "每主机 5 req/s（突发 10），每主机并发 2、全局 16，抖动最多 40 ms，同一任务的相同 GET 缓存 30 s，429/503 最多重试 3 次。",
  },
  {
    value: "aggressive",
    label: "激进",
    limits:
      "每主机 20 req/s（突发 40），每主机并发 4、全局 32，抖动最多 5 ms，同一任务的相同 GET 缓存 10 s，429/503 最多重试 2 次。",
  },
];

// NoiseProfileCard sets the target noise profile and shows the per-host
// counters of the current minute.
export function NoiseProfileCard() {
  const [status, setStatus] = React.useState<NoiseStatus | null>(null);
  const [loading, setLoading] = React.useState(false);
  const [saving, setSaving] = React.useState(false);

  const refresh = React.useCallback(() => {
    setLoading(true);
    api
      .noiseStatus()
      .then(setStatus)
      .catch((e) => toast.error(`加载噪声计数失败：${(e as Error).message}`))
      .finally(() => setLoading(false));
  }, []);
  React.useEffect(() => {
    refresh();
  }, [refresh]);

  const save = (value: NoiseProfileName) => {
    setSaving(true);
    api
      .setSettings({ noise_profile: value })
      .then(() => {
        toast.success(`噪声配置已切换为 ${profiles.find((p) => p.value === value)?.label ?? value}`);
        refresh();
      })
      .catch((e) => toast.error(`保存失败：${(e as Error).message}`))
      .finally(() => setSaving(false));
  };

  const current = profiles.find((p) => p.value === status?.profile) ?? profiles[0];
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <GaugeIcon className="size-4" />
          目标噪声
        </CardTitle>
        <CardDescription>
          调节 VulnHunter 自身发往目标的请求节奏（WebFetch、http 自定义工具、enrich 探测），并设置
          智能体提示词中的低频慢速指引。开启流量捕获后，走代理的 Bash 命令（curl、
          wget、python-requests…）也会被调速，但仅限速率与抖动：并发、缓存与重试限制只作用于
          VulnHunter 自身的请求。nmap 这类原始扫描器以及绕过代理的命令不受调速；这只是
          尽力而为，不构成安全边界。该设置优先于 VH_NOISE_PROFILE，对下一次请求生效。
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-4">
          <Label htmlFor="noise-profile" className="text-sm font-normal text-muted-foreground">
            配置
          </Label>
          <Select
            value={status?.profile ?? ""}
            disabled={!status || saving}
            onValueChange={(v) => save(v as NoiseProfileName)}
          >
            <SelectTrigger id="noise-profile" className="w-48 shrink-0">
              <SelectValue placeholder="加载中…" />
            </SelectTrigger>
            <SelectContent>
              {profiles.map((p) => (
                <SelectItem key={p.value} value={p.value}>
                  {p.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <p className="text-muted-foreground text-xs">{current.limits}</p>
        <div className="flex items-center justify-between gap-4">
          <span className="font-medium text-sm">主机（当前分钟）</span>
          <Button variant="outline" size="sm" onClick={refresh} disabled={loading}>
            <RefreshCwIcon data-icon="inline-start" className={loading ? "animate-spin" : undefined} />
            刷新
          </Button>
        </div>
        {status?.hosts.length ? (
          <Table aria-label="各主机噪声计数">
            <TableHeader>
              <TableRow>
                <TableHead>主机</TableHead>
                <TableHead className="text-right">RPM</TableHead>
                <TableHead className="text-right">峰值 RPM</TableHead>
                <TableHead className="text-right">并发（峰值）</TableHead>
                <TableHead className="text-right">去重次数</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {status.hosts.map((h) => (
                <TableRow key={h.host}>
                  <TableCell className="max-w-48 truncate font-mono text-xs" title={h.host}>
                    {h.host}
                  </TableCell>
                  <TableCell className="text-right">{h.rpm}</TableCell>
                  <TableCell className="text-right">{h.peak_rpm}</TableCell>
                  <TableCell className="text-right">
                    {h.inflight} ({h.peak_inflight})
                  </TableCell>
                  <TableCell className="text-right">{h.duplicates_avoided}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : (
          <p className="text-muted-foreground text-sm">
            {status?.profile === "off" ? "关闭状态下不统计任何请求" : "暂无受调速的请求"}
          </p>
        )}
      </CardContent>
    </Card>
  );
}
