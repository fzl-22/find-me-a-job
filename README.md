# Find Me A Job

## How to?

Build image locally:

```bash
docker build . -t find-me-a-job:latest
```

Run image locally:

```bash
docker run --env-file .env find-me-a-job \
  --advanced-title-filter="('Software' | 'Backend' | 'Mobile' | 'DevOps' | 'Cloud' | 'Site Reliability' | 'Developer')" \
  --location-filter="Indonesia OR Malaysia" \
  --type-filter="FULL_TIME,CONTRACTOR" \
  --limit=100 \
  --description-filter="Golang OR TypeScript OR Node.js OR JavaScript OR AWS OR Terraform OR Docker" \
  --ai-work-arrangement-filter="On-site,Hybrid,Remote OK,Remote Solely"
```