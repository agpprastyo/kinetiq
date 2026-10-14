<script lang="ts">
  import { goto } from "$app/navigation";
  import { authClient } from "$lib/auth-client";

  let name = $state("");
  let email = $state("");
  let password = $state("");
  let error = $state("");
  let loading = $state(false);

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    error = "";
    if (!name || !email || !password) {
      error = "Please fill in all fields";
      return;
    }

    if (password.length < 8) {
      error = "Password must be at least 8 characters long";
      return;
    }

    loading = true;
    try {
      const res = await authClient.signUp.email({
        name,
        email,
        password,
      });

      if (res.error) {
        error = res.error.message || "Failed to create account. Please try again.";
      } else {
        goto("/app");
      }
    } catch (err: any) {
      error = err.message || "An unexpected error occurred during registration.";
    } finally {
      loading = false;
    }
  }
</script>

<div class="auth-page">
  <div class="auth-card card">
    <div class="auth-header">
      <div class="logo-mark">⚡</div>
      <h2>Create your account</h2>
      <p class="subtitle">Start ingesting and querying events with StreamPulse</p>
    </div>

    {#if error}
      <div class="alert-error" role="alert">
        {error}
      </div>
    {/if}

    <form onsubmit={handleSubmit} class="auth-form">
      <div class="form-group">
        <label for="name">Full Name</label>
        <input
          id="name"
          type="text"
          bind:value={name}
          placeholder="Jane Doe"
          class="input-field"
          required
          disabled={loading}
        />
      </div>

      <div class="form-group">
        <label for="email">Email</label>
        <input
          id="email"
          type="email"
          bind:value={email}
          placeholder="jane@example.com"
          class="input-field"
          required
          disabled={loading}
        />
      </div>

      <div class="form-group">
        <label for="password">Password (min 8 characters)</label>
        <input
          id="password"
          type="password"
          bind:value={password}
          placeholder="••••••••"
          class="input-field"
          required
          minlength={8}
          disabled={loading}
        />
      </div>

      <button type="submit" class="btn btn-primary w-full" disabled={loading}>
        {#if loading}
          Creating account...
        {:else}
          Create Account
        {/if}
      </button>
    </form>

    <div class="auth-footer">
      <span>Already have an account?</span>
      <a href="/login">Sign in</a>
    </div>
  </div>
</div>

<style>
  .auth-page {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1.5rem;
  }

  .auth-card {
    width: 100%;
    max-width: 400px;
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .auth-header {
    text-align: center;
  }

  .logo-mark {
    font-size: 2rem;
    margin-bottom: 0.5rem;
  }

  h2 {
    font-size: 1.5rem;
    font-weight: 700;
  }

  .subtitle {
    font-size: 0.875rem;
    color: var(--text-muted);
    margin-top: 0.25rem;
  }

  .auth-form {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  label {
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .w-full {
    width: 100%;
    padding: 0.625rem;
  }

  .auth-footer {
    display: flex;
    justify-content: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    color: var(--text-muted);
  }
</style>
