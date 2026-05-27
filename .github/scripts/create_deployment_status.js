async function createDeploymentStatus({ github, context, core }) {
    const tag = process.env.RELEASE_TAG;
    const env = process.env.ENVIRONMENT;
    let state = process.env.STATE;
    const deploymentId = process.env.DEPLOYMENT_ID;
    const { owner, repo } = context.repo;

    const validStates = ["error", "failure", "inactive", "in_progress", "pending", "queued", "success"];
    if (!validStates.includes(state)) {
        state = "pending";
    }

    if (state === "in_progress") {
        const deployment = await github.rest.repos.createDeployment({
            owner,
            repo,
            ref: tag,
            auto_merge: false,
            environment: env,
            production_environment: env === "prod",
            description: tag,
            required_contexts: [],
        });
        const id = deployment.data.id;
        core.setOutput("deployment_id", id);
        await github.rest.repos.createDeploymentStatus({
            owner,
            repo,
            deployment_id: id,
            state: "in_progress",
            log_url: `${process.env.GITHUB_SERVER_URL}/${owner}/${repo}/actions/runs/${process.env.GITHUB_RUN_ID}`,
        });
    } else {
        if (!deploymentId) {
            core.setFailed("DEPLOYMENT_ID is required when STATE is not in_progress");
            return;
        }
        await github.rest.repos.createDeploymentStatus({
            owner,
            repo,
            deployment_id: parseInt(deploymentId),
            state,
            log_url: `${process.env.GITHUB_SERVER_URL}/${owner}/${repo}/actions/runs/${process.env.GITHUB_RUN_ID}`,
        });
    }
}

module.exports = { createDeploymentStatus };
