# Semantic Kernel

[microsoft/semantic-kernel](https://github.com/microsoft/semantic-kernel) at
[`64005c77870a3b8a157f8aefefd45093f1e6fc00`](https://github.com/microsoft/semantic-kernel/commit/64005c77870a3b8a157f8aefefd45093f1e6fc00),
MIT
([LICENSE](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/LICENSE)),
Python and .NET SDKs (the `java/` directory holds only a README). The
README says Semantic Kernel "is now Microsoft Agent Framework"
([README.md](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/README.md)).

The grep found no home, XDG or AppData resolution in `python/semantic_kernel`
or `dotnet/src`. Vector stores persist only when the caller passes a path:
Chroma's `persist_directory` is `None` by default
([chroma.py:80-111](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/python/semantic_kernel/connectors/chroma.py#L80-L111)),
as is USearch's
([usearch_memory_store.py:126-145](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/python/semantic_kernel/connectors/memory_stores/usearch/usearch_memory_store.py#L126-L145)).

The one per-user file is opt-in. The .NET MS Graph plugin's
`LocalUserMSALCredentialManager.CreateAsync()` builds an MSAL token cache
named `sk.msal.cache` in `MsalCacheHelper.UserRootDirectory`
([LocalUserMSALCredentialManager.cs:53-70](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/dotnet/src/Plugins/Plugins.MsGraph/Connectors/CredentialManagers/LocalUserMSALCredentialManager.cs#L53-L70));
only two .NET samples call it. Per OS, checked in
[AzureAD/microsoft-authentication-library-for-dotnet](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet) at
[`2d15026e7f9e3e84d27f0b97a9d620273eb8860c`](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/commit/2d15026e7f9e3e84d27f0b97a9d620273eb8860c):

- Windows: `AppData/Local/sk.msal.cache`, a DPAPI-encrypted file
  ([SharedUtilities.cs:120-124](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/blob/2d15026e7f9e3e84d27f0b97a9d620273eb8860c/src/client/Microsoft.Identity.Client.Extensions.Msal/Shared/SharedUtilities.cs#L120-L124),
  [Storage.cs:72-74](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/blob/2d15026e7f9e3e84d27f0b97a9d620273eb8860c/src/client/Microsoft.Identity.Client.Extensions.Msal/Storage.cs#L72-L74)).
- macOS: `~/sk.msal.cache` is only touched; the token goes to the Keychain
  ([MacKeyChainAccessor.cs:74](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/blob/2d15026e7f9e3e84d27f0b97a9d620273eb8860c/src/client/Microsoft.Identity.Client.Extensions.Msal/Accessors/MacKeyChainAccessor.cs#L74)).
- Linux: the token goes to the keyring, with a plaintext file fallback at
  `~/sk.msal.cache`
  ([Storage.cs:84-92](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/blob/2d15026e7f9e3e84d27f0b97a9d620273eb8860c/src/client/Microsoft.Identity.Client.Extensions.Msal/Storage.cs#L84-L92)).
- All three also get a `.lockfile` sidecar
  ([MsalCacheHelper.cs:387](https://github.com/AzureAD/microsoft-authentication-library-for-dotnet/blob/2d15026e7f9e3e84d27f0b97a9d620273eb8860c/src/client/Microsoft.Identity.Client.Extensions.Msal/MsalCacheHelper.cs#L387)).

It does not execute on the host by default: the Python code tool,
`sessions_python_tool`, runs code in remote Azure Container Apps sessions
([sessions_python_tool/](https://github.com/microsoft/semantic-kernel/blob/64005c77870a3b8a157f8aefefd45093f1e6fc00/python/semantic_kernel/core_plugins/sessions_python_tool/__init__.py#L3)),
and the grep found no local subprocess use.

**No catalog line:** no default state under the home, and the only
per-user file is an opt-in MS Graph token cache from a plugin used in
samples. If it is wanted later, a secret-only line
`semantic-kernel|AppData/Local/sk.msal.cache*` would be the form.
Confidence high for the negative; the Linux plaintext fallback condition
(`UseLinuxUnencryptedFallback`) was not traced into Semantic Kernel, which
does not set it.
