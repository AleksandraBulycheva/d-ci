package main

import (
    "fmt"
    "github.com/olekukonko/tablewriter"
    "github.com/spf13/cobra"
    "github.com/yourname/d-ci/internal/pkg/gitlab"
    "os"
)

var version = "0.1.0"

var listBranch string
var listStatus string
var listLimit int

var logsPipelineID int

var triggerBranch string
var triggerVars map[string]string = map[string]string{}
var triggerToken string

func main() {
    var rootCmd = &cobra.Command{Use: "d-ci"}

    var versionCmd = &cobra.Command{
        Use:   "version",
        Short: "Show version",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Println("d-ci version", version)
        },
    }

    var listCmd = &cobra.Command{
        Use:   "list",
        Short: "List CI pipelines",
        Run: func(cmd *cobra.Command, args []string) {
            pipelines, err := gitlab.GetPublicPipelines(278964, listLimit, listBranch, listStatus)
            if err != nil {
                fmt.Println("Ошибка запроса:", err)
                return
            }
            table := tablewriter.NewWriter(os.Stdout)
            table.SetHeader([]string{"ID", "Status", "Branch", "URL"})

            for _, p := range pipelines {
                table.Append([]string{
                    fmt.Sprintf("%d", p.ID),
                    p.Status,
                    p.Ref,
                    p.WebURL,
                })
            }
            table.Render()
        },
    }

    var logsCmd = &cobra.Command{
        Use:   "logs",
        Short: "Show logs of pipeline/job",
        Run: func(cmd *cobra.Command, args []string) {
            if logsPipelineID == 0 {
                fmt.Println("Ошибка: укажите --pipeline ID для просмотра логов")
                return
            }

            logs, err := gitlab.GetJobLogs(278964, logsPipelineID)
            if err != nil {
                fmt.Println("Ошибка при загрузке логов:", err)
                return
            }
            fmt.Println("=== Логи пайплайна ===")
            fmt.Println(logs)
        },
    }

    var triggerCmd = &cobra.Command{
        Use:   "trigger",
        Short: "Trigger a pipeline",
        Run: func(cmd *cobra.Command, args []string) {
            err := gitlab.TriggerPipeline(278964, triggerBranch, triggerVars, triggerToken)
            if err != nil {
                fmt.Println("Ошибка запуска пайплайна:", err)
                return
            }
            fmt.Println("Пайплайн успешно запущен!")
        },
    }

    listCmd.Flags().StringVar(&listBranch, "branch", "", "Фильтр по ветке")
    listCmd.Flags().StringVar(&listStatus, "status", "", "Фильтр по статусу (success,running,failed...)")
    listCmd.Flags().IntVar(&listLimit, "limit", 10, "Сколько выводить (по умолчанию 10)")

    logsCmd.Flags().IntVar(&logsPipelineID, "pipeline", 0, "ID пайплайна для логов")

    triggerCmd.Flags().StringVar(&triggerBranch, "branch", "main", "Ветка для запуска пайплайна")
    triggerCmd.Flags().StringToStringVar(&triggerVars, "var", nil, "Параметры пайплайна key=value")
    triggerCmd.Flags().StringVar(&triggerToken, "token", "", "GitLab API токен")

    rootCmd.AddCommand(versionCmd)
    rootCmd.AddCommand(listCmd)
    rootCmd.AddCommand(logsCmd)
    rootCmd.AddCommand(triggerCmd)

    rootCmd.Execute()
}
