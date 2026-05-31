package main

import (
	"fmt"

	"github.com/urfave/cli/v3"
	"github.com/yannamsellem/policy-document-service/internal/infrastructure/messaging"
)

func AMQPFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "amqp-url",
			Usage:   "Full AMQP connection URL (overrides individual AMQP settings)",
			Sources: cli.EnvVars("AMQP_URL"),
		},
		&cli.StringFlag{
			Name:    "amqp-host",
			Usage:   "AMQP host address",
			Value:   "localhost",
			Sources: cli.EnvVars("AMQP_HOST"),
		},
		&cli.StringFlag{
			Name:    "amqp-port",
			Usage:   "AMQP port",
			Value:   "5672",
			Sources: cli.EnvVars("AMQP_PORT"),
		},
		&cli.StringFlag{
			Name:    "amqp-user",
			Usage:   "AMQP username",
			Sources: cli.EnvVars("AMQP_USER"),
		},
		&cli.StringFlag{
			Name:    "amqp-password",
			Usage:   "AMQP password",
			Sources: cli.EnvVars("AMQP_PASSWORD"),
		},
	}
}

func InitAMQP(cmd *cli.Command) (*messaging.RabbitMQEventBus, error) {
	url := cmd.String("amqp-url")
	if url == "" {
		host := cmd.String("amqp-host")
		port := cmd.String("amqp-port")
		user := cmd.String("amqp-user")
		password := cmd.String("amqp-password")
		url = fmt.Sprintf("amqp://%s:%s@%s:%s/", user, password, host, port)
	}

	return messaging.NewRabbitMQEventBus(url)
}
