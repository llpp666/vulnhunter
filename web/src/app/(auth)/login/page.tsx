"use client";

import { useEffect, useRef, useState } from "react";

import { useRouter } from "next/navigation";

import { AlertTriangle, ShieldCheck } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { auth } from "@/lib/auth";

export default function LoginPage() {
  const router = useRouter();
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [checking, setChecking] = useState(true);
  const [agreed, setAgreed] = useState(false);
  const [termsOpen, setTermsOpen] = useState(false);
  const [readToEnd, setReadToEnd] = useState(false);
  const termsBodyRef = useRef<HTMLDivElement>(null);

  // Scroll to the bottom of the terms (including when everything fits without scrolling) to unlock "Agree".
  function handleTermsScroll() {
    const el = termsBodyRef.current;
    if (!el) return;
    if (el.scrollTop + el.clientHeight >= el.scrollHeight - 8) setReadToEnd(true);
  }

  useEffect(() => {
    if (!termsOpen) return;
    // Reset on open, and cover the case where the content is shorter than one screen and never fires a scroll.
    setReadToEnd(false);
    const el = termsBodyRef.current;
    if (el && el.scrollHeight <= el.clientHeight + 8) setReadToEnd(true);
  }, [termsOpen]);

  useEffect(() => {
    // Already signed in — go straight to the main UI (static export has no middleware to do this redirect).
    const token = auth.getToken();
    if (token) {
      // localStorage may still hold credentials while the cookie is gone. Sync first, then start a fresh request,
      // so a server-side guard or route cache cannot bounce the redirect back to the login page still in its checking state.
      auth.setToken(token);
      window.location.replace("/function/tasks");
      return;
    }
    api
      .authStatus()
      .then(({ initialized }) => {
        if (!initialized) router.replace("/setup");
      })
      .catch(() => setError("无法连接后端服务"))
      .finally(() => setChecking(false));
  }, [router]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!agreed) {
      setError("需先阅读并同意使用条款");
      return;
    }
    setLoading(true);
    setError("");
    try {
      const { token } = await api.login("VulnHunter", password);
      auth.setToken(token);
      window.location.replace("/function/tasks");
    } catch {
      setError("用户名或密码错误");
    } finally {
      setLoading(false);
    }
  }

  if (checking) {
    return (
      <div role="status" className="flex min-h-dvh items-center justify-center text-muted-foreground">
        正在检查登录状态…
      </div>
    );
  }

  return (
    <div className="flex h-dvh">
      {/* Left panel */}
      <div className="hidden flex-col items-center justify-center bg-primary p-12 text-center lg:flex lg:w-1/3">
        <div className="relative flex items-center justify-center">
          <div className="absolute size-80 rounded-full border border-primary-foreground/10" />
          <div className="absolute size-60 rounded-full border border-primary-foreground/15" />
          <div className="absolute size-40 rounded-full border border-primary-foreground/20" />
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src="/logo.png" alt="VulnHunter" width={160} height={160} className="relative" />
        </div>
      </div>

      {/* Right panel */}
      <div className="flex w-full items-center justify-center bg-background p-8 lg:w-2/3">
        <div className="w-full max-w-md space-y-10 py-24 lg:py-32">
          <div className="space-y-4 text-center">
            <h2 className="text-2xl font-medium tracking-tight">登录</h2>
            <p className="mx-auto max-w-xl text-muted-foreground">欢迎回来，输入密码继续使用 VulnHunter</p>
          </div>
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="space-y-1.5">
              <Label htmlFor="username">用户名</Label>
              <Input id="username" value="VulnHunter" readOnly className="bg-muted text-muted-foreground" />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="password">密码</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="输入密码"
                autoFocus
                autoComplete="current-password"
              />
            </div>
            <div className="flex items-start gap-2">
              <Checkbox
                id="agree-terms"
                checked={agreed}
                onCheckedChange={(v) => setAgreed(v === true)}
                className="mt-0.5"
              />
              <Label htmlFor="agree-terms" className="text-sm font-normal leading-relaxed text-muted-foreground">
                我已阅读并同意
                <button
                  type="button"
                  onClick={() => setTermsOpen(true)}
                  className="mx-0.5 font-medium text-primary underline-offset-4 hover:underline"
                >
                  使用条款
                </button>
              </Label>
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
            <Button type="submit" className="w-full" disabled={loading || !password || !agreed}>
              {loading ? "登录中…" : "登录"}
            </Button>
          </form>
        </div>
      </div>

      <Dialog open={termsOpen} onOpenChange={setTermsOpen}>
        <DialogContent className="gap-0 p-0 sm:max-w-2xl">
          <DialogHeader className="flex-row items-center gap-3 border-b px-6 py-4">
            <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <ShieldCheck className="size-5" />
            </div>
            <div className="space-y-0.5">
              <DialogTitle className="text-base">VulnHunter 使用条款与免责声明</DialogTitle>
              <p className="text-xs text-muted-foreground">
                版本 v1.1 · 生效日期 2026-10-11 · 登录前需完整阅读以下全部条款
              </p>
            </div>
          </DialogHeader>

          <div
            ref={termsBodyRef}
            onScroll={handleTermsScroll}
            className="max-h-[60vh] space-y-5 overflow-y-auto px-6 py-5 text-sm leading-relaxed text-muted-foreground"
          >
            <p className="rounded-lg border bg-muted/40 p-3 text-foreground/80">
              本《使用条款与免责声明》（下称“本声明”）是你与 VulnHunter 项目作者及贡献者之间关于使用本软件的协议。使用前需仔细阅读并完整理解各条款，尤其是以加粗或色块标注的免责、责任限制与禁止性条款。
              <span className="font-medium text-foreground">
                {" "}
                你一旦以任何方式下载、安装、访问或使用本软件，即视为已阅读、理解并同意接受本声明的全部约束。
              </span>
            </p>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  1
                </span>
                第 1 条 · 定义与开源许可
              </h4>
              <p className="pl-7">
                本软件（VulnHunter）是依据 GNU Affero 通用公共许可证 v3.0（AGPL-3.0）发布的开源程序。你可在该许可证下自由使用、复制、修改和分发；但任何衍生作品（包括通过网络向第三方提供的在线服务）同样必须以 AGPL-3.0 许可开源，并向其用户公开完整的对应源代码。AGPL-3.0 的完整条款以随附的 LICENSE 文件为准。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  2
                </span>
                第 2 条 · 允许的使用范围
              </h4>
              <p className="pl-7">
                本软件是安全测试平台。你可在以下情形使用：在自行搭建的环境中用于个人学习、代码研究与技术验证；对自有系统进行安全测试；在取得所有者明确授权的前提下对第三方系统进行安全测试；以及在漏洞赏金或漏洞披露计划的书面范围内、遵守该计划交战规则进行测试。你有责任获取并保留授权凭证、保持在授权范围内，并对本软件代你执行的每一项操作的安全性与适度性负责。
              </p>
            </section>

            <section className="space-y-2">
              <h4 className="flex items-center gap-2 font-medium text-destructive">
                <span className="flex size-5 items-center justify-center rounded-md bg-destructive/10 text-xs font-semibold text-destructive">
                  3
                </span>
                <AlertTriangle className="size-4" />
                第 3 条 · 禁止行为
              </h4>
              <ul className="ml-7 list-decimal space-y-1.5 rounded-lg border border-destructive/20 bg-destructive/5 p-3 pl-8 text-foreground/80 marker:text-destructive/70">
                <li>
                  严禁对未取得所有者明确授权测试的系统进行扫描、探测、利用或攻击，或在获得授权后超出授权范围及计划交战规则；
                </li>
                <li>严禁将本软件用于非法入侵、数据窃取、敲诈勒索、拒绝服务（DoS/DDoS）或任何破坏性、犯罪性活动；</li>
                <li>严禁移除、篡改或规避本软件及其输出中的任何版权、许可或安全声明；</li>
                <li>严禁从事违反你所在国家或地区法律法规及监管规定的任何行为。</li>
              </ul>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  4
                </span>
                第 4 条 · 知识产权
              </h4>
              <p className="pl-7">
                本软件的版权及相关知识产权归项目作者与贡献者所有，并在 AGPL-3.0 许可范围内向你授予相应权利。除该许可明确授予的权利外，本声明不再以明示或暗示方式授予你其他权利。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  5
                </span>
                第 5 条 · 数据与隐私
              </h4>
              <p className="pl-7">
                本软件为可自行部署的开源程序；作者不运营任何中心化服务，也不收集或上传你的使用数据。你在使用过程中生成、处理或接触的全部数据均由你掌控，其合法性与安全性由你负责；因数据处理不当产生的任何后果由你自行承担。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  6
                </span>
                第 6 条 · 合规与法律责任
              </h4>
              <p className="pl-7">
                你需自行遵守所在国家或地区关于网络安全、数据安全与个人信息保护、计算机犯罪等方面的全部法律法规（例如关于未经授权访问计算机系统、个人信息保护，以及你所在司法辖区对安全研究人员与渗透测试人员责任的相关法律）。
                <span className="font-medium text-foreground">
                  {" "}
                  因你违反上述法律法规或本声明而产生的一切法律责任与后果，由你独自承担，与本软件作者及贡献者无关。
                </span>
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  7
                </span>
                第 7 条 · 免责声明与责任限制
              </h4>
              <p className="pl-7">
                本软件按“原样”（AS IS）及“可用”（AS AVAILABLE）提供，不附带任何明示或暗示的担保，包括但不限于适销性、特定用途适用性、准确性及不侵权担保。在适用法律允许的最大范围内，本软件作者及贡献者对因使用或无法使用本软件（无论使用是否得当）而产生的任何直接、间接、偶然、特殊或后果性损失不承担责任，包括但不限于数据丢失、系统损坏、业务中断、利润损失或法律纠纷。
              </p>
            </section>

            <section className="space-y-1.5">
              <h4 className="flex items-center gap-2 font-medium text-foreground">
                <span className="flex size-5 items-center justify-center rounded-md bg-muted text-xs font-semibold text-muted-foreground">
                  8
                </span>
                第 8 条 · 条款变更与最终解释
              </h4>
              <p className="pl-7">
                作者可根据法律法规或项目发展需要不时更新本声明；更新版本随项目发布，自发布之日起生效，你继续使用本软件即表示接受修订后的条款。在法律允许的范围内，作者对本声明保留最终解释权。本声明任何条款被认定无效的，其余条款继续有效。
              </p>
            </section>
          </div>

          <DialogFooter className="mx-0 mb-0 flex-col items-stretch gap-2 rounded-b-xl px-6 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-xs text-muted-foreground">
              {readToEnd ? "已读完全部条款" : "滚动条款至底部以确认"}
            </p>
            <DialogClose asChild>
              <Button
                type="button"
                disabled={!readToEnd}
                onClick={() => {
                  setAgreed(true);
                  setError("");
                }}
              >
                我已阅读并同意全部条款
              </Button>
            </DialogClose>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
