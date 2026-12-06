package src

import (
	"bufio"
	"slices"
	"strconv"
	"strings"
)

func init() {
	Entryfns[6] = Day06
}

// number is defined by the index in the array
type light struct {
	num int
	connections []*light
	distance int
}

var allLights [2027]light
func Day06(file *bufio.Reader) {
	lines := FileToStrings(file)
	for _, line := range lines {
		twoparts := strings.Split(line, "-")
		this, err:= strconv.Atoi(twoparts[0])
		if err != nil {panic(err)}
		allLights[this].distance = -1
		allLights[this].num = this
		list := strings.Split(twoparts[1], ",")
		for _, other := range list {
			other, err:= strconv.Atoi(other)
			if err != nil {panic(err)}
			addConnection(&allLights[this], &allLights[other])
		}
	}
	lights := allLights[:]
	//lights := removeEmpty(allLights[:])
	//removeEmpty(allLights[:])
	for i := range allLights {
		println("Count:", i)
		allLights[i].distance = getDistance(&allLights[i], []*light{})
		printlight(&allLights[i])
	}
	for i := range lights{ println("Light: ", lights[i].num, "\n\tconnections: ", len(lights[i].connections), "\n\tdistance: ", lights[i].distance) }
}

func addConnection(sourceLight *light, otherLight *light) {
	if !slices.Contains(sourceLight.connections, otherLight){
		sourceLight.connections = append(sourceLight.connections, otherLight)
	}
	if !slices.Contains(otherLight.connections, sourceLight) {
		otherLight.connections = append(otherLight.connections, sourceLight)
	}
}

func getDistance(thisLight *light, doneLights []*light) (minDist int){
	println("Depth:", len(doneLights))
	if len(thisLight.connections) < 4 {
		return 1
	}
	if thisLight.distance > 0 {
		return thisLight.distance
	}
	for i := range thisLight.connections {
		if slices.Contains(doneLights, thisLight.connections[i]) { continue }
		otherDist := getDistance(thisLight.connections[i], append(doneLights, thisLight))
		if minDist == 0 && otherDist > 0 {
			minDist = otherDist
			continue
		} else if minDist > otherDist {
			minDist = otherDist
			continue
		}
	}
	return
}

func removeEmpty(in []light) (out []light){
	for i := range in {
		if len(in[i].connections) != 0 {
			if slices.ContainsFunc(in[i].connections[:], func(l *light)bool {return l.num == 0}){
				var con []*light
				for _,l := range in[i].connections {
					if l.num != 0 {
						con = append(con, l)
					}
				}
				in[i].connections = con
			}
			out = append(out, in[i])
		} else {
		}
	}
	return
}

func printlight(l *light) {
	println("Light: ", l.num, "\n\tconnections: ", len(l.connections), "\n\tdistance: ", l.distance)
}
