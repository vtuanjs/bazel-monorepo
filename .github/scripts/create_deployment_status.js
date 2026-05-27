async function createDeploymentStatus({ github, context, core }) {
    let state = process.env.STATE;
    const deploymentId = process.env.DEPLOYMENT_ID;
    const { owner, repo } = context.repo;

    const validStates = ["error", "failure", "inactive", "in_progress", "pending", "queued", "success"];
    if (!validStates.includes(state)) {
        state = "pending";
    }

    if (!deploymentId) {
        core.setFailed("DEPLOYMENT_ID is required");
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

module.exports = { createDeploymentStatus };
