using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Diagnostics.HealthChecks;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Diagnostics.HealthChecks;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;

namespace FxTrading.BuildingBlocks.Hosting;

/// <summary>
/// Process defaults shared by every service: JSON logs, health probes and a bounded graceful shutdown.
/// </summary>
public static class ServiceDefaults
{
    /// <summary>Health checks with this tag run on the liveness probe; all checks run on readiness.</summary>
    public const string LiveTag = "live";

    /// <summary>Liveness probe path: the process is up and not deadlocked.</summary>
    public const string LivenessPath = "/healthz";

    /// <summary>Readiness probe path: the service can take traffic (dependencies are reachable).</summary>
    public const string ReadinessPath = "/readyz";

    private static readonly TimeSpan ShutdownTimeout = TimeSpan.FromSeconds(10);

    /// <summary>
    /// Registers logging, health checks and shutdown settings. Call it first in <c>Program.cs</c>.
    /// </summary>
    public static TBuilder AddServiceDefaults<TBuilder>(this TBuilder builder)
        where TBuilder : IHostApplicationBuilder
    {
        ArgumentNullException.ThrowIfNull(builder);

        builder.Logging.ClearProviders();
        builder.Logging.AddJsonConsole(options =>
        {
            options.IncludeScopes = true;
            options.UseUtcTimestamp = true;
            options.TimestampFormat = "O";
        });

        builder.Services
            .AddHealthChecks()
            .AddCheck("self", () => HealthCheckResult.Healthy(), tags: [LiveTag]);

        // Kubernetes sends SIGTERM and waits terminationGracePeriodSeconds (30 s by default);
        // in-flight requests get this long to finish.
        builder.Services.Configure<HostOptions>(options => options.ShutdownTimeout = ShutdownTimeout);

        return builder;
    }

    /// <summary>Maps the liveness and readiness probes.</summary>
    public static WebApplication MapServiceDefaults(this WebApplication app)
    {
        ArgumentNullException.ThrowIfNull(app);

        app.MapHealthChecks(LivenessPath, new HealthCheckOptions
        {
            Predicate = check => check.Tags.Contains(LiveTag),
        });
        app.MapHealthChecks(ReadinessPath);

        return app;
    }
}
