const errors: Record<string, string> = {
  required: "Enter your email and password.",
  registration: "Enter your email, username, and password.",
  credentials: "The email or password is incorrect.",
  invalid: "Check your details and try again.",
  email: "An account with this email already exists. Try logging in.",
  username: "That username is already in use. Choose another.",
  password: "Use at least 12 characters and no more than 1,024 bytes for your password.",
  confirmation: "Your passwords do not match.",
  service: "We cannot reach the sign-in service right now. Please try again.",
  logout: "We could not sign you out. Please try again.",
  conflict: "Another request renewed this session. Choose Continue session to check again.",
};

export function getErrorMessage(code: unknown): string | undefined {
  return typeof code === "string" && Object.hasOwn(errors, code) ? errors[code] : undefined;
}

export function getNotice(code: unknown): string | undefined {
  if (code === "signed-out") return "You have been signed out.";
  if (code === "expired") return "Your session ended. Please log in again.";
}
