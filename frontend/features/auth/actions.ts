"use server";

import { redirect } from "next/navigation";
import { applyAuthCookies, getResponseError, requestAuth } from "./api";
import { MAX_USERNAME_LENGTH } from "./constants";
import { getSession } from "./session";
import { getReturnPath, withReturnPath } from "./return-path";

function field(data: FormData, name: string): string {
  const value = data.get(name);
  return typeof value === "string" ? value : "";
}

export async function login(data: FormData): Promise<never> {
  const next = getReturnPath(field(data, "next"));
  const email = field(data, "email").trim().toLowerCase();
  const password = field(data, "password");
  if (!email || !password) redirect(withReturnPath("/login?error=required", next));
  if (email.length > 255 || new TextEncoder().encode(password).length > 1024) redirect(withReturnPath("/login?error=invalid", next));
  const response = await requestAuth("login", { email, password });
  if (!response) redirect(withReturnPath("/login?error=service", next));
  if (!response.ok) redirect(withReturnPath(`/login?error=${response.status === 401 ? "credentials" : response.status === 400 ? "invalid" : "service"}`, next));
  await applyAuthCookies(response);
  redirect(next);
}

export async function register(data: FormData): Promise<never> {
  const next = getReturnPath(field(data, "next"));
  const email = field(data, "email").trim().toLowerCase();
  const username = field(data, "username").trim();
  const password = field(data, "password");
  if (!email || !username || !password) redirect(withReturnPath("/register?error=registration", next));
  if (email.length > 255 || Array.from(username).length > MAX_USERNAME_LENGTH) redirect(withReturnPath("/register?error=invalid", next));
  if (Array.from(password).length < 12 || new TextEncoder().encode(password).length > 1024) redirect(withReturnPath("/register?error=password", next));
  if (password !== field(data, "confirmPassword")) redirect(withReturnPath("/register?error=confirmation", next));
  const response = await requestAuth("register", { email, username, password });
  if (!response) redirect(withReturnPath("/register?error=service", next));
  if (!response.ok) {
    const error = await getResponseError(response);
    const code = error === "email already registered" ? "email" : error === "username already used" ? "username" : response.status === 400 ? "invalid" : "service";
    redirect(withReturnPath(`/register?error=${code}`, next));
  }
  await applyAuthCookies(response);
  redirect(next);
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
    redirect(withReturnPath("/login?notice=expired", next));
  }
  if (!response.ok) redirect(`/session?error=service${suffix}`);
  await applyAuthCookies(response);
  redirect(next);
}
