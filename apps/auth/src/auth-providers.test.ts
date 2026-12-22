import { describe, expect, it } from "bun:test";
import { getConfiguredSocialProviders } from "./auth";

describe("getConfiguredSocialProviders (Refs #120)", () => {
  it("disables providers when credentials are missing or placeholders", () => {
    expect(getConfiguredSocialProviders({})).toEqual({ google: false, github: false });
    expect(
      getConfiguredSocialProviders({
        GOOGLE_CLIENT_ID: "kinetiq-google-client-id-placeholder",
        GOOGLE_CLIENT_SECRET: "kinetiq-google-client-secret-placeholder",
        GITHUB_CLIENT_ID: "",
        GITHUB_CLIENT_SECRET: "secret",
      })
    ).toEqual({ google: false, github: false });
  });

  it("enables only providers with real clientId and clientSecret", () => {
    expect(
      getConfiguredSocialProviders({
        GOOGLE_CLIENT_ID: "123456.apps.googleusercontent.com",
        GOOGLE_CLIENT_SECRET: "GOCSPX-real-secret",
      })
    ).toEqual({ google: true, github: false });

    expect(
      getConfiguredSocialProviders({
        GITHUB_CLIENT_ID: "Ov23liRealClientId",
        GITHUB_CLIENT_SECRET: "real-github-secret",
      })
    ).toEqual({ google: false, github: true });
  });
});
