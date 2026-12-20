using System.Net;
using FxTrading.BuildingBlocks.Hosting;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.TestHost;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Diagnostics.HealthChecks;

namespace FxTrading.BuildingBlocks.Tests;

public sealed class ServiceDefaultsTests
{
    [Theory]
    [InlineData(ServiceDefaults.LivenessPath, true, HttpStatusCode.OK)]
    [InlineData(ServiceDefaults.ReadinessPath, true, HttpStatusCode.OK)]
    // A failing dependency makes the pod unready but must not get it restarted.
    [InlineData(ServiceDefaults.LivenessPath, false, HttpStatusCode.OK)]
    [InlineData(ServiceDefaults.ReadinessPath, false, HttpStatusCode.ServiceUnavailable)]
    [InlineData("/nope", true, HttpStatusCode.NotFound)]
    public async Task Probes_ReportDependencyHealth(string path, bool dependencyHealthy, HttpStatusCode expected)
    {
        await using var app = await StartAppAsync(dependencyHealthy);
        using var client = app.GetTestClient();

        using var response = await client.GetAsync(new Uri(path, UriKind.Relative), TestContext.Current.CancellationToken);

        Assert.Equal(expected, response.StatusCode);
    }

    private static async Task<WebApplication> StartAppAsync(bool dependencyHealthy)
    {
        var builder = WebApplication.CreateSlimBuilder();
        builder.WebHost.UseTestServer();
        builder.AddServiceDefaults();
        builder.Services.AddHealthChecks().AddCheck(
            "dependency",
            () => dependencyHealthy ? HealthCheckResult.Healthy() : HealthCheckResult.Unhealthy("down"));

        var app = builder.Build();
        app.MapServiceDefaults();
        await app.StartAsync(TestContext.Current.CancellationToken);
        return app;
    }
}
