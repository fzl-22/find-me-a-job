# Find Me a Job

`find-me-a-job` is a command-line tool that automatically fetches the latest job postings from LinkedIn, filters them based on your preferences, analyzes them using AI (Google Gemini) against your resume, and sends email notifications with the results.

I built this project to automate the tedious process of searching for jobs on LinkedIn. I wanted a way to quickly find relevant job postings, sort them by relevance to my specific resume, and receive a digest without having to manually search and filter every day.

## Features

- **Automated Job Search:** Fetches the latest job postings from LinkedIn via RapidAPI.
- **AI-Powered Resume Matching:** Uses Google Gemini to analyze job descriptions against your resume.
  - **Scoring:** Assigns a match score (0-100) to every job.
  - **Reasoning:** Provides a concise reason for the match score.
  - **Skill Gap Analysis:** Identifies matching skills and missing skills.
  - **Schema Mode:** Utilizes Gemini's Structured Outputs to enforce a strict JSON schema for machine-readable results.
- **Advanced Filtering:** Filters jobs based on title, location, description, job type, experience level, and work arrangement.
- **Concurrent Processing:** Uses efficient concurrency to analyze multiple jobs simultaneously.
- **Email Notifications:** Sends job search results directly in the HTML email body (no CSV attachment).
- **Optional AI Analysis:** Controlled by `AI_ENABLED` (default `false`); when disabled, AI analysis is skipped and AI columns are omitted from the email.
- **Dockerized:** Ready to run as a scheduled task or in CI/CD pipelines.
- **GitHub Actions Integration:** Includes a pre-configured CI/CD workflow (`.github/workflows/find-jobs-daily.yml`) to automate the daily job search.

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

    **Required Configuration:**
    You must configure the following in your `.env`:
    - **LinkedIn API:** Get your key from [RapidAPI](https://rapidapi.com/fantastic-jobs-fantastic-jobs-default/api/linkedin-job-search-api).
    - **AI Configuration:** Set `AI_PROVIDER=gemini` and `AI_MODEL` (e.g., `gemini-2.5-flash`).
    - **Gemini API Key:** Ensure `GEMINI_API_KEY` is set (required by the Google GenAI SDK).
    - **Resume:** Paste your resume text into `USER_RESUME_CONTENT`.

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
        --offset=0 \
        --concurrency=10
    ```

### With Make

```bash
make run ARGS="--advanced-title-filter=\"('Software' | 'Backend' | 'Mobile' | 'DevOps' | 'Cloud' | 'Site Reliability' | 'Developer')\" --location-filter=\"Indonesia OR Malaysia\" --description-filter=\"Golang OR TypeScript OR Node.js OR JavaScript OR AWS OR Terraform OR Docker\" --type-filter=\"FULL_TIME,CONTRACTOR\" --ai-work-arrangement-filter=\"On-site,Hybrid,Remote OK,Remote Solely\" --ai-experience-level-filter=\"0-2,2-5\" --limit=100 --offset=0 --concurrency=10"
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
    --offset=0 \
    --concurrency=10
```

## Flags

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
| `concurrency`                | Max concurrency for AI analysis (higher = faster but more API rate limits).                                           | 10                                       |

## AI Analysis Logic

The application uses a specifically crafted prompt to act as an "Expert Technical Recruiter". It evaluates the compatibility of your resume against each job description based on:

1. **Tech Stack Match**: Languages, frameworks, and tools.
2. **Experience Level Match**: Years of experience and seniority.
3. **Domain Knowledge Match**: Industry specific problems and knowledge.

> _Note: Generic soft skills are ignored unless critical to the role (e.g., "Team Lead")_.

### Schema Mode (Structured Outputs)

To ensure reliability, the application enables **Schema Mode** (JSON Schema enforcement). Instead of asking the AI to "please output JSON", we strictly define the output structure in the API call.

This guarantees that Gemini **always** returns a valid JSON object containing exactly the required fields (`match_score`, `match_reason`, `matching_skills`, `missing_skills`), completely eliminating hallucinated formats.

## Automation

This project uses GitHub Actions to automate the job search process. The workflow is defined in `.github/workflows/find-jobs-daily.yml`.

The workflow runs daily at 5:00 PM UTC and fetches the latest job postings from LinkedIn. It then sends an email notification with the new job postings.

To enable the workflow, you need to set up the following repository secrets and variables:

### Secrets

- `RAPID_LINKEDIN_API_KEY`: Your RapidAPI LinkedIn API key.
- `MAILER_PASSWORD`: Your email app password.
- `GEMINI_API_KEY`: Your Google Gemini API Key.

### Variables

- `APP_RECIPIENT_EMAILS`: A comma-separated list of recipient email addresses.
- `APP_TIMEOUT_SECONDS`: The maximum duration (in seconds) the application is allowed to run before timing out. Defaults to 60 seconds if not set.
- `USER_RESUME_CONTENT`: (Required if `AI_ENABLED=true`) The raw text content of your resume for AI analysis.
- `AI_ENABLED`: Set to `true` to enable AI resume matching (defaults to `false`).
- `AI_PROVIDER`: Set to gemini.
- `AI_MODEL`: Set to your desired model (e.g., gemini-1.5-flash).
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
- `PARAM_CONCURRENCY`: The concurrency level for AI analysis.
- `RAPID_LINKEDIN_API_BASE_URL`: The RapidAPI LinkedIn API base URL.
- `RAPID_LINKEDIN_API_HOST`: The RapidAPI LinkedIn API host.
- `TZ`: The timezone to use.

## What to Do Next?

[x] Resume matching using LLM, resulting a match score and match reason columns to the CSV export.

[ ] For any job with a match score > 80, automatically generate a tailored cover letter. Save the cover letters as txt files, zip them, and attach the zip file to the email.

[ ] Add support for other AI providers (OpenAI, Anthropic).

[ ] Add a persistent database to track jobs already seen and avoid duplicates in emails.
