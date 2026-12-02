export async function waitForTideFeed<T extends {Loading?: boolean}>(path: string, data: T): Promise<T> {
  if (!data.Loading) {
    return data;
  }

  const status = document.getElementById("tide-loading")!;
  status.hidden = false;
  while (data.Loading) {
    await new Promise<void>((resolve) => window.setTimeout(resolve, 5000));
    try {
      const response = await fetch(path);
      if (response.ok) {
        data = await response.json() as T;
      }
    } catch {
      // Retry if Deck is briefly unavailable during rollout.
    }
  }
  status.hidden = true;
  return data;
}
