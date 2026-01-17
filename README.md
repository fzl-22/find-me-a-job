# Find Me a Job

`find-me-a-job` is a command-line tool that automatically fetches the latest job postings from LinkedIn, filters them based on your preferences, and can be configured to send email notifications.

I built this project to automate the tedious process of searching for jobs on LinkedIn. I wanted a way to quickly find relevant job postings without having to manually search and filter them every day.

## Features

- **Automated Job Search:** Fetches the latest job postings from LinkedIn.
- **Advanced Filtering:** Filters jobs based on title, location, description, job type, experience level, and work arrangement.
- **CSV Export:** Exports the filtered job postings to a CSV file.
- **Email Notifications:** Sends email notifications for new job postings.
- **Dockerized:** Ready to run as a scheduled task or in CI/CD pipelines.
- **GitHub Actions Integration:** Includes a GitHub Actions workflow to automate the job search process.

## Setup Locally

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/your-username/find-me-a-job.git
    cd find-me-a-job
    ```

2.  **Create a `.env` file:**

    Copy the example environment file:

    ```bash
    cp .env.example .env
    ```

    Adjust the `.env` according to your desired configuration.

    > _Note_: You can get your `RAPID_LINKEDIN_API_KEY` from [RapidAPI](https://rapidapi.com/p/linkedin-job-search-api). Basic plan (free) is enough.

3.  **Install dependencies:**

    ```bash
    make install
    ```

## Usage

### With Docker

1.  **Build the Docker image:**

    ```bash
    docker build . -t find-me-a-job:latest
    ```

2.  **Run the Docker container:**

    ```bash
    docker run --env-file .env find-me-a-job \
        --advanced-title-filter="('Software' | 'Backend' | 'Mobile' | 'DevOps' | 'Cloud' | 'Site Reliability' | 'Developer')" \
        --location-filter="Indonesia OR Malaysia" \
        --description-filter="Golang OR TypeScript OR Node.js OR JavaScript OR AWS OR Terraform OR Docker" \
        --type-filter="FULL_TIME,CONTRACTOR" \
        --ai-work-arrangement-filter="On-site,Hybrid,Remote OK,Remote Solely" \
        --ai-experience-level-filter="0-2,2-5" \
        --limit=100 \
        --offset=0
    ```

### With Make

```bash
make run ARGS="--advanced-title-filter=\"('Software' | 'Backend' | 'Mobile' | 'DevOps' | 'Cloud' | 'Site Reliability' | 'Developer')\" --location-filter=\"Indonesia OR Malaysia\" --description-filter=\"Golang OR TypeScript OR Node.js OR JavaScript OR AWS OR Terraform OR Docker\" --type-filter=\"FULL_TIME,CONTRACTOR\" --ai-work-arrangement-filter=\"On-site,Hybrid,Remote OK,Remote Solely\" --ai-experience-level-filter=\"0-2,2-5\" --limit=100 --offset=0"
```

### With Go

```bash
make build

bin/find-me-a-job \
    --advanced-title-filter="('Software' | 'Backend' | 'Mobile' | 'DevOps' | 'Cloud' | 'Site Reliability' | 'Developer')" \
    --location-filter="Indonesia OR Malaysia" \
    --description-filter="Golang OR TypeScript OR Node.js OR JavaScript OR AWS OR Terraform OR Docker" \
    --type-filter="FULL_TIME,CONTRACTOR" \
    --ai-work-arrangement-filter="On-site,Hybrid,Remote OK,Remote Solely" \
    --ai-experience-level-filter="0-2,2-5" \
    --limit=100 \
    --offset=0
```

## Search Flags

| Flag                         | Description                                                                                                           | Default                                  |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| `advanced-title-filter`      | Advanced Title filter which enables more features like parenthesis, 'AND', and prefix searching.                      |                                          |
| `location-filter`            | Filter on location.                                                                                                   |                                          |
| `description-filter`         | Filter on the job description.                                                                                        |                                          |
| `type-filter`                | Filter on a specific job type. The options are: CONTRACTOR, FULL_TIME, INTERN, OTHER, PART_TIME, TEMPORARY, VOLUNTEER | `CONTRACTOR,FULL_TIME`                   |
| `ai-experience-level-filter` | AI-based experience level (years).                                                                                    | `0-2,2-5`                                |
| `ai-work-arrangement-filter` | Filter for work arrangement: On-site, Hybrid, Remote OK, Remote Solely                                                | `On-site,Hybrid,Remote OK,Remote Solely` |
| `description-type`           | Return the job's full description.                                                                                    | `text`                                   |
| `limit`                      | Limit results (10-100).                                                                                               | `100`                                    |
| `offset`                     | Pagination offset.                                                                                                    | `0`                                      |

## Automation

This project uses GitHub Actions to automate the job search process. The workflow is defined in `.github/workflows/find-jobs-daily.yml`.

The workflow runs daily at 5:00 PM UTC and fetches the latest job postings from LinkedIn. It then sends an email notification with the new job postings.

To enable the workflow, you need to set up the following repository secrets and variables:

### Secrets

- `RAPID_LINKEDIN_API_KEY`: Your RapidAPI LinkedIn API key.
- `MAILER_PASSWORD`: Your email password.
- `DOCKERHUB_TOKEN`: Your DockerHub token.

### Variables

- `APP_RECIPIENT_EMAILS`: A comma-separated list of recipient email addresses.
- `APP_TIMEOUT_SECONDS`: The maximum duration (in seconds) the application is allowed to run before timing out. Defaults to 60 seconds if not set.
- `DOCKERHUB_USERNAME`: Your DockerHub username.
- `MAILER_HOST`: Your email host.
- `MAILER_PORT`: Your email port.
- `MAILER_USERNAME`: Your email username.
- `MAILER_FROM`: Your email from address.
- `PARAM_ADVANCED_TITLE_FILTER`: The advanced title filter to use.
- `PARAM_LOCATION_FILTER`: The location filter to use.
- `PARAM_TYPE_FILTER`: The type filter to use.
- `PARAM_DESCRIPTION_FILTER`: The description filter to use.
- `PARAM_AI_WORK_ARRANGEMENT_FILTER`: The AI work arrangement filter to use.
- `PARAM_AI_EXPERIENCE_LEVEL_FILTER`: The AI experience level filter to use.
- `PARAM_DESCRIPTION_TYPE`: The description type to use.
- `PARAM_LIMIT`: The limit to use.
- `PARAM_OFFSET`: The offset to use.
- `RAPID_LINKEDIN_API_BASE_URL`: The RapidAPI LinkedIn API base URL.
- `RAPID_LINKEDIN_API_HOST`: The RapidAPI LinkedIn API host.
- `TZ`: The timezone to use.

## What to Do Next?

- Resume matching using LLM, resulting a match score and match reason columns to the CSV export.
- For any job with a match score > 80, automaticaly generate a tailored cover letter. Save the cover letters as txt files, zip them, and attach the zip file to the email.
