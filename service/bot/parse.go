package bot

import (
	"fmt"
	"strings"
	"regexp"
)

type Argument struct {
	Name  string
	Field string
}

type Choice struct {
	Text string
	Id string
	Command string
}

type ResponseData struct {
	Message string
	Image []byte
	Caption string
	Files []ResponseFile
	Name string
	Choices []Choice
}

type ResponseFile struct {
	Name string
	Title string
	FileName string
	MimeType string
	FileExtension string
	Data []byte
}

type Command struct {
	Name        string
	Description string
	Args        []Argument
	Execute     func([]string) (ResponseData, error)
}

type Parser struct {
	Commands []Command
}

type ArgumentFieldType int

const (
	Field ArgumentFieldType = iota
	OptionalField
	OptionalFieldList
)

var (
	re_optionalFieldList = regexp.MustCompile(`^<(.*)>\[,<(.*)>...\]$`)
	re_optionalField = regexp.MustCompile(`^\[<(.*)>\]$`)
	re_field = regexp.MustCompile(`^<(.*)>$`)
)

func IdentifyField(field string) ArgumentFieldType {
	if len(re_optionalFieldList.FindStringIndex(field)) > 0 {
		return OptionalFieldList
	}
	if len(re_optionalField.FindStringIndex(field)) > 0 {
		return OptionalField
	}
	if len(re_field.FindStringIndex(field)) > 0 {
		return Field
	}

	return 0
}

func (a *Argument) ArgumentType() ArgumentFieldType {
	return IdentifyField(a.Field)
}

func (p *Parser) CreateCommand(name string, description string, args []Argument, exec func([]string) (ResponseData, error)) (cmd Command) {
	return Command{Name: name, Description: description, Args: args, Execute: exec}
}


func (p *Parser) AddCommand(command Command) {
	p.Commands = append(p.Commands, command)
}

func (p *Parser) CreateArgument(name string, field string) Argument {
	return Argument{Name: name, Field: field}
}

func (p *Parser) Arguments(args ...Argument) []Argument {
	return args
}

func (p *Parser) ParseArgs(token []string) (data ResponseData, err error) {
	if len(token) == 0 {
		data = ResponseData{Message: "Too few arguments"}
		return
	}
	var cmdName = token[0]
	for _, cmd := range p.Commands {
		if cmd.Name == cmdName {
			data, err = cmd.Execute(token[1:])
			break
		}
	}

	return
}

func (p *Parser) Parse(command string) (data ResponseData, err error) {
	var token = strings.Split(command, " ")

	var cmdName = token[0]

	for _, cmd := range p.Commands {
		if cmd.Name == cmdName {
			data, err = cmd.Execute(token[1:])
			break
		}
	}

	return
}

func CreateRootParser() (parser *Parser) {
	RootParser := Parser{Commands: make([]Command, 0)}
	RootParser.AddCommand(Command{
		Name:        "help",
		Description: "This Help.",
		Args:        make([]Argument, 0),
		Execute: func(args []string) (data ResponseData, err error) {
			data.Message = `
Help List of all commands and their arguments:
----------------------------------------------

| Commands may have [optional] values

`
			for _, cmd := range RootParser.Commands {
				data.Message += fmt.Sprintf("Command: '%s' - %s\n", cmd.Name, cmd.Description)
				for _, arg := range cmd.Args {
					data.Message += fmt.Sprintf(" - '%s': %s \n", arg.Name, arg.Field)
				}
				data.Message += "\n"
			}
			return data, err
		},
	})

	return &RootParser
}
