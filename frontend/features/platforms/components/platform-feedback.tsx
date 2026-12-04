import { platformError, platformNotice } from "../messages";

export function PlatformFeedback({ error, notice }: { error?: unknown; notice?: unknown }) {
  const problem = platformError(error);
  const message = platformNotice(notice);
  return <>{problem && <p role="alert">{problem}</p>}{message && !problem && <p role="status">{message}</p>}</>;
}

export function PlatformAccessProblem({ status, retry }: { status: "forbidden" | "unavailable"; retry: string }) {
  return <>
    <p role="alert">{status === "forbidden" ? "An active account is required to manage a creator platform." : "We cannot load your platform right now. Your session has not been cleared."}</p>
    {status === "unavailable" && <p><a href={retry}>Try again</a></p>}
    <p><a href="/account">My account</a></p>
  </>;
}
