"use client";

import { useEffect, useRef } from "react";

// The only custom client behavior: renew an expired access session once.
// The ordinary submit button still works with JavaScript disabled.
export function AutoSubmit({ formId }: { formId: string }) {
  const submitted = useRef(false);
  useEffect(() => {
    const form = document.getElementById(formId);
    if (!submitted.current && form instanceof HTMLFormElement) {
      submitted.current = true;
      form.requestSubmit();
    }
  }, [formId]);
  return null;
}
