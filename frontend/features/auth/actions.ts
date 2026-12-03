"use server";

import { redirect } from "next/navigation";
import { applyAuthCookies, getResponseError, requestAuth } from "./api";
import { getSession } from "./session";
import { getReturnPath } from "./return-path";

function field(data: FormData, name: string): string {
  const value = data.get(name);
  return typeof value === "string" ? value : "";
}

export async function login(data: FormData): Promise<never> {
  const email = field(data, "email").trim().toLowerCase();
  const password = field(data, "password");
  if (!email || !password) redirect("/login?error=required");
  if (email.length > 255 || new TextEncoder().encode(password).length > 1024) redirect("/login?error=invalid");
  const response = await requestAuth("login", { email, password });
  if (!response) redirect("/login?error=service");
  if (!response.ok) redirect(`/login?error=${response.status === 401 ? "credentials" : response.status === 400 ? "invalid" : "service"}`);
  await applyAuthCookies(response);
  redirect("/account");
}

export async function register(data: FormData): Promise<never> {
  const email = field(data, "email").trim().toLowerCase();
  const username = field(data, "username").trim();
  const password = field(data, "password");
  if (!email || !username || !password) redirect("/register?error=registration");
  if (email.length > 255 || username.length > 100) redirect("/register?error=invalid");
  if (Array.from(password).length < 12 || new TextEncoder().encode(password).length > 1024) redirect("/register?error=password");
  if (password !== field(data, "confirmPassword")) redirect("/register?error=confirmation");
  const response = await requestAuth("register", { email, username, password });
  if (!response) redirect("/register?error=service");
  if (!response.ok) {
    const error = await getResponseError(response);
    const code = error === "email already registered" ? "email" : error === "username already used" ? "username" : response.status === 400 ? "invalid" : "service";
    redirect(`/register?error=${code}`);
  }
  await applyAuthCookies(response);
  redirect("/account");
}

export async function logout(): Promise<never> {
  const response = await requestAuth("logout");
  if (!response?.ok) redirect("/account?error=logout");
  await applyAuthCookies(response);
  redirect("/login?notice=signed-out");
}

export async function refreshSession(data: FormData): Promise<never> {
  const next = getReturnPath(field(data, "next"));
  const current = await getSession();
  if (current.status === "authenticated") redirect(next);
  const suffix = `&next=${encodeURIComponent(next)}`;
  if (current.status === "unavailable") redirect(`/session?error=service${suffix}`);
  const response = await requestAuth("refresh");
  if (!response) redirect(`/session?error=service${suffix}`);
  // Never clear replacement cookies set by another concurrent refresh request.
  if (response.status === 409) redirect(`/session?error=conflict${suffix}`);
  if (response.status === 401) {
    await applyAuthCookies(response);
    redirect("/login?notice=expired");
  }
  if (!response.ok) redirect(`/session?error=service${suffix}`);
  await applyAuthCookies(response);
  redirect(next);
}
