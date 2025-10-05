package api

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"Nuclear_Rocket_Engine/internal/app/handler"
	"Nuclear_Rocket_Engine/internal/app/repository"
)

func Start() {
	repo, _ := repository.NewRepository()
	h := handler.New(repo)

	r := gin.Default()
	r.LoadHTMLGlob("../../templates/*")
	r.Static("/static", "../../recources")

	r.GET("/", h.GetGases)
	r.GET("/gases", h.GetGases)
	r.GET("/gases/:id", h.GetGasInfo)
	r.GET("/impulse_calculation", h.GetImpulseCalculation)
	r.GET("/impulse_calculation/:id", h.GetImpulseCalculation)

	addr := ":8080"
	logrus.Infof("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		logrus.Fatal(err)
	}
}
